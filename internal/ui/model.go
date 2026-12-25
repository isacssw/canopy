package ui

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/config"
	"github.com/isacssw/canopy/internal/worktree"
)

// ── Soft-delete state ────────────────────────────────────────────────────────

type pendingDeleteState struct {
	wtPath   string
	branch   string
	ag       *agent.Agent
	secsLeft int
	id       int // ticks from an earlier (undone) delete carry another id
}

// ── State entry ─────────────────────────────────────────────────────────────

type entry struct {
	wt         worktree.Worktree
	agent      *agent.Agent
	unread     bool
	prevStatus agent.Status
}

// ── Modes ───────────────────────────────────────────────────────────────────

type mode int

const (
	modeNormal mode = iota
	modeNewWorktree
	modeNewWorktreeBase
	modeSendInput
	modeDiff
	modeAgentPicker
	modeHelp
	modePalette
	modeThemePicker
)

// ── Messages ─────────────────────────────────────────────────────────────────

type agentChangedMsg struct{ wtPath string }
type worktreesRefreshedMsg struct {
	entries []entry
	start   bool   // start the agent in selPath once it's listed
	done    string // optional success message, e.g. "created feat/x"
	selPath string // optional path to select after the refresh
}
type errMsg struct{ err error }
type diffReadyMsg struct {
	path     string
	result   worktree.DiffResult
	branch   string
	keepFile string // re-select this file after a reload
}
type killDoneMsg struct{ wtPath string }
type editorDoneMsg struct {
	name string
	err  error
}
type toastExpiredMsg struct{ id int }

type deleteCountdownMsg struct{ id, secsLeft int }

// ── Toasts ───────────────────────────────────────────────────────────────────

type toastKind int

const (
	toastInfo toastKind = iota
	toastSuccess
	toastWarn
	toastError
)

type toast struct {
	kind toastKind
	text string
	id   int
	path string // worktree the message is about; selecting it clears the message
}

// ── Model ────────────────────────────────────────────────────────────────────

type Model struct {
	cfg     *config.Config
	entries []entry
	cursor  int
	mode    mode
	width   int
	height  int

	keys keyMap

	// The selected agent's output. outputVP only does the scrolling: it holds one
	// empty line per output line, and visibleOutput draws the lines in view.
	outputVP    viewport.Model
	outputSnap  string   // the snapshot outputLines came from
	outputLines []string // cleaned, not yet coloured or cut to the pane
	outputExit  string   // "exit 1" under the output of a crashed agent, or ""

	// Diff view state
	diffFiles  []worktree.DiffFile
	diffCursor int
	diffBranch string
	diffFileVP viewport.Model // scrolls diffLines, like outputVP
	diffLines  []string       // the selected file's patch, not yet coloured

	worktreeScroll int // first visible entry index in worktree panel

	input textinput.Model

	newBranch string // temp storage during two-step new-worktree flow

	pickerCursor int
	pickerAgents []config.AgentProfile

	// Palette
	paletteInput  textinput.Model
	paletteCursor int
	paletteFrom   mode

	// Theme picker
	themeCursor   int
	themeOriginal string

	// Guide
	guideVP viewport.Model

	toast    toast
	toastSeq int

	listPerPage int // rows the list drew last frame, for mouse hit-testing

	showOutput bool // narrow windows: output pane instead of the list
	quitArmed  bool // q pressed once while a delete is pending

	busy    string // shown with a spinner while a slow action runs
	spinner spinner.Model

	program *tea.Program

	theme           Theme
	outputColors    outputColorMode
	outputColorsSet bool // the config chose output_colors explicitly
	st              styles
	painter         *painter          // for theme; nil until first used
	remapper        *themeRemapper    // for theme; nil until first used
	rows            map[rowKey]string // drawn worktree rows, for theme
	reduceMotion    bool
	pendingDelete   *pendingDeleteState
}

type outputColorMode string

const (
	outputColorModePreserve outputColorMode = "preserve"
	outputColorModePlain    outputColorMode = "plain"
	outputColorModeAdaptive outputColorMode = "adaptive"
)

// Seam for tests: saving the theme writes the user's config.
var saveTheme = func(name string) error {
	return config.Update(func(c *config.Config) { c.Theme = name })
}

func New(cfg *config.Config) *Model {
	themeName := ""
	reduce := os.Getenv("CANOPY_REDUCE_MOTION") != ""
	if cfg != nil {
		themeName = cfg.Theme
		reduce = reduce || cfg.ReduceMotion
	}

	m := &Model{
		cfg:          cfg,
		keys:         newKeyMap(),
		input:        newTextInput(80),
		paletteInput: newTextInput(60),
		reduceMotion: reduce,
		spinner:      spinner.New(spinner.WithSpinner(spinner.MiniDot)),
	}
	m.outputColorsSet = cfg != nil && cfg.OutputColors != ""
	m.applyTheme(ThemeByName(themeName))
	return m
}

func newTextInput(limit int) textinput.Model {
	ti := textinput.New()
	ti.Prompt = ""
	ti.CharLimit = limit
	// A steady cursor in short modal inputs: calmer, and nothing to animate.
	ti.Cursor.SetMode(cursor.CursorStatic)
	return ti
}

// visibleRows is how many worktrees the list shows.
func (m *Model) visibleRows(l layout) int {
	if m.listPerPage > 0 {
		return m.listPerPage
	}
	return max(1, l.bodyH-1)
}

// rowVisible reports whether worktree i is drawn in the list right now.
func (m *Model) rowVisible(i int) bool {
	l := m.layout()
	if l.tooSmall || (l.single && (m.showOutput || m.showingDiff())) {
		return false
	}
	return i >= m.worktreeScroll && i < m.worktreeScroll+m.visibleRows(l)
}

func (m *Model) SetProgram(p *tea.Program) { m.program = p }

// applyTheme switches every style to t without touching any other state.
func (m *Model) applyTheme(t Theme) {
	m.theme = t
	m.st = newStyles(t)
	m.painter, m.remapper, m.rows = nil, nil, map[rowKey]string{}
	if !m.outputColorsSet {
		m.outputColors = resolveOutputColorMode(m.cfg, t)
	}
	m.input.TextStyle = m.st.fg
	m.input.PlaceholderStyle = m.st.muted
	m.input.Cursor.Style = m.st.accent
	m.paletteInput.TextStyle = m.st.fg
	m.paletteInput.PlaceholderStyle = m.st.muted
	m.paletteInput.Cursor.Style = m.st.accent
	m.spinner.Style = m.st.accent
}

// setTheme applies the named theme and, when save is true, stores it in the config.
func (m *Model) setTheme(name string, save bool) tea.Cmd {
	t := ThemeByName(name)
	m.applyTheme(t)
	if !save {
		return nil
	}
	if m.cfg != nil {
		m.cfg.Theme = t.Name
	}
	return func() tea.Msg {
		if err := saveTheme(t.Name); err != nil {
			return errMsg{fmt.Errorf("theme %s applied but not saved: %w", t.Label, err)}
		}
		return toastMsg{kind: toastSuccess, text: "theme: " + t.Label + " (saved)"}
	}
}

type toastMsg struct {
	kind toastKind
	text string
}

// notify shows a message in the footer for a few seconds.
func (m *Model) notify(kind toastKind, text string) tea.Cmd {
	if text == "" {
		return nil
	}
	m.toastSeq++
	m.toast = toast{kind: kind, text: text, id: m.toastSeq}
	d := 3 * time.Second
	if kind == toastError || kind == toastWarn {
		d = 7 * time.Second
	}
	id := m.toastSeq
	return tea.Tick(d, func(time.Time) tea.Msg { return toastExpiredMsg{id: id} })
}

// startBusy shows label with a spinner until stopBusy.
func (m *Model) startBusy(label string) tea.Cmd {
	m.busy = label
	if m.reduceMotion {
		return nil
	}
	return m.spinner.Tick
}

func (m *Model) stopBusy() { m.busy = "" }

// ── Init ─────────────────────────────────────────────────────────────────────

func (m *Model) Init() tea.Cmd {
	return m.refreshWorktrees()
}

// ── Update ───────────────────────────────────────────────────────────────────

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizePanels()
		return m, nil

	case worktreesRefreshedMsg:
		var selPath string
		if sel := m.selected(); sel != nil {
			selPath = sel.wt.Path
		}
		if msg.selPath != "" {
			selPath = msg.selPath
		}
		m.entries = msg.entries
		m.cursor = 0
		if i := m.indexByPath(selPath); i >= 0 {
			m.cursor = i
		}
		for idx := range m.entries {
			m.bindAgentOnChange(m.entries[idx].wt.Path, m.entries[idx].agent)
		}
		if m.mode == modeDiff && (m.selected() == nil || m.selected().wt.Path != selPath) {
			m.mode = modeNormal // the worktree under review is gone
		}
		m.resizePanels() // the list's width follows the longest branch
		m.syncOutputViewport()
		if msg.done != "" {
			m.stopBusy()
			if msg.start && m.selected() != nil && m.selected().wt.Path == msg.selPath {
				return m, tea.Batch(m.notify(toastSuccess, msg.done), m.startRun())
			}
			return m, m.notify(toastSuccess, msg.done)
		}
		return m, nil

	case agentChangedMsg:
		var cmd tea.Cmd
		idx := m.indexByPath(msg.wtPath)
		if idx >= 0 {
			e := &m.entries[idx]
			newStatus := e.agent.Status()
			if e.prevStatus != agent.StatusWaiting && newStatus == agent.StatusWaiting {
				if idx != m.cursor {
					e.unread = true
					// The row's ▲ is the signal, and the header's "▲ n  w" when the
					// row is out of view; no extra message.
				}
				fmt.Fprint(os.Stderr, "\a") // bell — stderr safe; Bubbletea owns stdout
			}
			e.prevStatus = newStatus
		}
		m.syncOutputViewport()
		return m, cmd

	case killDoneMsg:
		m.stopBusy()
		m.syncOutputViewport()
		return m, m.notify(toastInfo, "agent stopped")

	case editorDoneMsg:
		if msg.err != nil {
			return m, m.notify(toastError, msg.name+": "+msg.err.Error())
		}
		cmds := []tea.Cmd{m.refreshWorktrees()}
		if m.mode == modeDiff && len(m.diffFiles) > 0 {
			cmds = append(cmds, m.openDiff(m.diffFiles[m.diffCursor].Name))
		}
		return m, tea.Batch(cmds...)

	case errMsg:
		m.stopBusy()
		return m, m.notify(toastError, msg.err.Error())

	case toastMsg:
		return m, m.notify(msg.kind, msg.text)

	case toastExpiredMsg:
		if msg.id == m.toast.id {
			m.toast = toast{}
		}
		return m, nil

	case spinner.TickMsg:
		if m.busy == "" || m.reduceMotion {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case diffReadyMsg:
		m.stopBusy()
		if sel := m.selected(); sel == nil || (msg.path != "" && sel.wt.Path != msg.path) {
			return m, nil // the cursor moved on before this diff arrived
		}
		if m.mode != modeNormal && m.mode != modeDiff {
			return m, nil
		}
		m.diffFiles = msg.result.Files
		m.diffCursor = 0
		if msg.keepFile != "" {
			for i, f := range m.diffFiles {
				if f.Name == msg.keepFile {
					m.diffCursor = i
				}
			}
		}
		m.diffBranch = msg.branch
		m.mode = modeDiff
		m.syncDiffViewport()
		return m, nil

	case deleteCountdownMsg:
		if m.pendingDelete == nil || msg.id != m.pendingDelete.id {
			return m, nil
		}
		if msg.secsLeft > 0 {
			m.pendingDelete.secsLeft = msg.secsLeft
			next, id := msg.secsLeft-1, msg.id
			return m, tea.Tick(time.Second, func(t time.Time) tea.Msg {
				return deleteCountdownMsg{id: id, secsLeft: next}
			})
		}
		return m, m.executePendingDelete()

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)
	}

	// Cursor blink and other messages for the active input.
	var cmd tea.Cmd
	switch m.mode {
	case modeNewWorktree, modeNewWorktreeBase, modeSendInput:
		m.input, cmd = m.input.Update(msg)
	case modePalette:
		m.paletteInput, cmd = m.paletteInput.Update(msg)
	}
	return m, cmd
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}

	switch m.mode {
	case modeNormal:
		return m.handleNormalKey(msg)
	case modeDiff:
		return m.handleDiffKey(msg)
	case modePalette:
		return m.handlePaletteKey(msg)
	case modeThemePicker:
		return m.handleThemeKey(msg)
	case modeHelp:
		return m.handleGuideKey(msg)

	case modeNewWorktree:
		// One step: ⏎ creates from the default base and starts the agent;
		// tab edits the base first.
		switch msg.String() {
		case "enter", "tab":
			m.newBranch = strings.TrimSpace(m.input.Value())
			if m.newBranch == "" {
				return m, nil
			}
			if msg.String() == "tab" {
				m.enterInput(modeNewWorktreeBase, m.defaultBase())
				return m, nil
			}
			return m, m.createWorktree(m.newBranch, m.defaultBase())
		case "esc":
			m.mode = modeNormal
			return m, nil
		}

	case modeNewWorktreeBase:
		switch msg.String() {
		case "enter":
			base := strings.TrimSpace(m.input.Value())
			if base == "" {
				base = m.defaultBase()
			}
			return m, m.createWorktree(m.newBranch, base)
		case "esc", "tab":
			m.enterInput(modeNewWorktree, m.newBranch)
			return m, nil
		}

	case modeSendInput:
		switch msg.String() {
		case "enter":
			text := strings.TrimSpace(m.input.Value())
			m.mode = modeNormal
			if text != "" && len(m.entries) > 0 {
				m.selected().agent.Send(text)
				return m, m.notify(toastSuccess, "sent")
			}
			return m, nil
		case "esc":
			m.mode = modeNormal
			return m, nil
		}

	case modeAgentPicker:
		switch {
		case key.Matches(msg, m.keys.Down):
			if m.pickerCursor < len(m.pickerAgents)-1 {
				m.pickerCursor++
			}
		case key.Matches(msg, m.keys.Up):
			if m.pickerCursor > 0 {
				m.pickerCursor--
			}
		case msg.String() == "enter":
			profile := m.pickerAgents[m.pickerCursor]
			m.mode = modeNormal
			return m, m.runAgentWithProfile(profile)
		case msg.String() == "esc" || msg.String() == "q":
			m.mode = modeNormal
		}
		return m, nil
	}

	var cmd tea.Cmd
	if m.mode == modeNewWorktree || m.mode == modeNewWorktreeBase || m.mode == modeSendInput {
		m.input, cmd = m.input.Update(msg)
	}
	return m, cmd
}

func (m *Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if !key.Matches(msg, m.keys.Quit) {
		m.quitArmed = false
	}
	if m.pendingDelete != nil && key.Matches(msg, m.keys.Undo) {
		m.pendingDelete = nil
		return m, m.notify(toastInfo, "delete undone")
	}
	switch {
	case key.Matches(msg, m.keys.SwitchPane) && m.layout().single:
		m.showOutput = !m.showOutput
		return m, nil
	case key.Matches(msg, m.keys.Up):
		m.moveCursor(-1)
		return m, nil
	case key.Matches(msg, m.keys.Down):
		m.moveCursor(1)
		return m, nil
	case key.Matches(msg, m.keys.ScrollUp):
		m.outputVP.ScrollUp(max(1, m.outputVP.Height/2))
		return m, nil
	case key.Matches(msg, m.keys.ScrollDown):
		m.outputVP.ScrollDown(max(1, m.outputVP.Height/2))
		return m, nil
	case key.Matches(msg, m.keys.Follow):
		m.outputVP.GotoBottom()
		return m, nil
	case key.Matches(msg, m.keys.Palette):
		m.openPalette(modeNormal)
		return m, nil
	case key.Matches(msg, m.keys.Primary):
		if len(m.entries) == 0 {
			m.enterInput(modeNewWorktree, "")
			return m, nil
		}
		if ok, why := needEntry(m); !ok {
			return m, m.notify(toastInfo, why)
		}
		// A live agent: attach. Exited or idle: run (a dead pane is still
		// reachable with a, to inspect it).
		if e := m.selected(); isActive(e.agent.Status()) && e.agent.SessionName() != "" {
			return m, m.attachAgent()
		}
		return m, m.startRun()
	case key.Matches(msg, m.keys.Answer):
		return m, m.answer(msg.String())
	case msg.String() == "esc":
		m.toast = toast{}
		return m, nil
	}
	if cmd, ok := m.dispatchKey(msg, false); ok {
		return m, cmd
	}
	return m, nil
}

// handleDiffKey handles keys while the output pane shows the selected
// worktree's diff. It's modeless: j/k still move between worktrees (showing
// the next one's diff), [ ] step through files and J/K scroll the patch.
func (m *Model) handleDiffKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := m.keys
	switch {
	case m.pendingDelete != nil && key.Matches(msg, k.Undo):
		m.pendingDelete = nil
		return m, m.notify(toastInfo, "delete undone")
	case key.Matches(msg, k.DiffClose):
		m.mode = modeNormal
	case key.Matches(msg, k.Answer):
		// The question isn't on screen in a diff: show it instead of answering blind.
		m.mode = modeNormal
		return m, nil
	case key.Matches(msg, k.Down), key.Matches(msg, k.Up):
		before := m.cursor
		if key.Matches(msg, k.Down) {
			m.moveCursor(1)
		} else {
			m.moveCursor(-1)
		}
		if m.cursor != before {
			return m, m.openDiff("")
		}
	case key.Matches(msg, k.DiffFile):
		if msg.String() == "]" && m.diffCursor < len(m.diffFiles)-1 {
			m.diffCursor++
		} else if msg.String() == "[" && m.diffCursor > 0 {
			m.diffCursor--
		}
		m.syncDiffViewport()
	case key.Matches(msg, k.DiffPage):
		if msg.String() == "K" || msg.String() == "pgup" {
			m.diffFileVP.ScrollUp(max(3, m.diffFileVP.Height/2))
		} else {
			m.diffFileVP.ScrollDown(max(3, m.diffFileVP.Height/2))
		}
	case key.Matches(msg, k.DiffTop):
		m.diffFileVP.GotoTop()
	case key.Matches(msg, k.DiffBottom):
		m.diffFileVP.GotoBottom()
	case key.Matches(msg, k.Palette):
		m.openPalette(modeDiff)
	default:
		// e, o, D, t, ? and the rest come from the same command table as the
		// palette. A dashboard action (⏎, i, w, x, n…) closes the diff and does
		// what it does there; any other key is ignored and the diff stays.
		if cmd, ok := m.dispatchKey(msg, true); ok {
			return m, cmd
		}
		if key.Matches(msg, k.Primary) || m.isDashboardKey(msg) {
			m.mode = modeNormal
			return m.handleNormalKey(msg)
		}
	}
	return m, nil
}

// ── Palette ──────────────────────────────────────────────────────────────────

func (m *Model) openPalette(from mode) {
	m.paletteFrom = from
	m.paletteCursor = 0
	m.paletteInput.Reset()
	m.paletteInput.Focus()
	m.mode = modePalette
}

func (m *Model) handlePaletteKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.filterCommands(m.paletteInput.Value(), m.paletteFrom == modeDiff)
	switch msg.String() {
	case "esc", "ctrl+p":
		m.mode = m.paletteFrom
		return m, nil
	case "up", "ctrl+k", "shift+tab":
		if m.paletteCursor > 0 {
			m.paletteCursor--
		}
		return m, nil
	case "down", "ctrl+j", "tab":
		if m.paletteCursor < len(items)-1 {
			m.paletteCursor++
		}
		return m, nil
	case "enter":
		if len(items) == 0 {
			return m, nil
		}
		it := items[min(m.paletteCursor, len(items)-1)]
		if !it.ok {
			return m, m.notify(toastInfo, it.reason)
		}
		m.mode = m.paletteFrom
		return m, it.cmd.run(m)
	}
	var cmd tea.Cmd
	before := m.paletteInput.Value()
	m.paletteInput, cmd = m.paletteInput.Update(msg)
	if m.paletteInput.Value() != before {
		m.paletteCursor = 0
	}
	return m, cmd
}

// ── Theme picker ─────────────────────────────────────────────────────────────

func (m *Model) openThemePicker() {
	m.themeOriginal = m.theme.Name
	m.themeCursor = 0
	for i, t := range builtinThemes {
		if t.Name == m.theme.Name {
			m.themeCursor = i
		}
	}
	m.paletteFrom = m.mode
	if m.paletteFrom == modePalette || m.paletteFrom == modeThemePicker {
		m.paletteFrom = modeNormal
	}
	m.mode = modeThemePicker
}

func (m *Model) handleThemeKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Down), msg.String() == "t", msg.String() == "tab":
		m.themeCursor = (m.themeCursor + 1) % len(builtinThemes)
		m.applyTheme(builtinThemes[m.themeCursor])
	case key.Matches(msg, m.keys.Up), msg.String() == "shift+tab":
		m.themeCursor = (m.themeCursor - 1 + len(builtinThemes)) % len(builtinThemes)
		m.applyTheme(builtinThemes[m.themeCursor])
	case msg.String() == "enter":
		m.mode = m.paletteFrom
		return m, m.setTheme(builtinThemes[m.themeCursor].Name, true)
	case msg.String() == "esc", msg.String() == "q":
		m.mode = m.paletteFrom
		m.applyTheme(ThemeByName(m.themeOriginal))
	}
	return m, nil
}

// ── Guide ────────────────────────────────────────────────────────────────────

func (m *Model) openGuide() {
	if m.mode != modeHelp {
		m.paletteFrom = m.mode
		if m.paletteFrom == modePalette {
			m.paletteFrom = modeNormal
		}
	}
	m.mode = modeHelp
	m.guideVP = viewport.New(0, 0)
	m.syncGuide()
}

func (m *Model) handleGuideKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Palette):
		m.openPalette(m.paletteFrom)
	case msg.String() == "esc", msg.String() == "q", msg.String() == "?", msg.String() == "enter":
		m.mode = m.paletteFrom
	case key.Matches(msg, m.keys.Down):
		m.guideVP.ScrollDown(1)
	case key.Matches(msg, m.keys.Up):
		m.guideVP.ScrollUp(1)
	case msg.String() == "pgdown", msg.String() == " ", msg.String() == "J":
		m.guideVP.ScrollDown(m.guideVP.Height)
	case msg.String() == "pgup", msg.String() == "K":
		m.guideVP.ScrollUp(m.guideVP.Height)
	}
	return m, nil
}

// ── Helpers ──────────────────────────────────────────────────────────────────

func (m *Model) selected() *entry {
	if m.cursor < 0 || m.cursor >= len(m.entries) {
		return nil
	}
	return &m.entries[m.cursor]
}

func (m *Model) moveCursor(delta int) {
	m.selectIndex(m.cursor + delta)
}

func (m *Model) selectIndex(i int) {
	if i < 0 || i >= len(m.entries) {
		return
	}
	changed := i != m.cursor
	m.cursor = i
	m.entries[i].unread = false
	if m.toast.path != "" && m.toast.path == m.entries[i].wt.Path {
		m.toast = toast{}
	}
	if changed {
		m.syncOutputViewport()
		m.outputVP.GotoBottom()
	}
}

// nextWaitingIndex is the next waiting agent after the cursor, wrapping, or -1.
func (m *Model) nextWaitingIndex() int {
	n := len(m.entries)
	for step := 1; step <= n; step++ {
		i := (m.cursor + step) % n
		if m.entries[i].agent.Status() == agent.StatusWaiting {
			if i == m.cursor && n > 1 {
				continue
			}
			return i
		}
	}
	return -1
}

func isActive(s agent.Status) bool {
	return s == agent.StatusRunning || s == agent.StatusWaiting
}

// menuRe matches a numbered option in an agent's menu ("❯ 1. Yes", "  2. No").
var menuRe = regexp.MustCompile(`^\s*[❯›>]?\s*([1-9])[.)]\s`)

// menuOptions is how many numbered options the waiting agent's last block of
// output offers (0 when it isn't a menu).
func menuOptions(snapshot string) int {
	snap, _ := cleanSnapshot(snapshot)
	n := 0
	for range 12 {
		i := strings.LastIndexByte(snap, '\n')
		line := ansi.Strip(snap[i+1:])
		if mm := menuRe.FindStringSubmatch(line); mm != nil {
			n = max(n, int(mm[1][0]-'0'))
		} else if strings.TrimSpace(line) == "" && n > 0 {
			break
		}
		if i < 0 {
			break
		}
		snap = snap[:i]
	}
	return n
}

// isDashboardKey reports whether msg runs a dashboard command.
func (m *Model) isDashboardKey(msg tea.KeyMsg) bool {
	for _, c := range m.commands() {
		if c.in(inDash) && len(c.key.Keys()) > 0 && key.Matches(msg, c.key) {
			return true
		}
	}
	return false
}

// answer picks option d in the selected agent's numbered menu.
func (m *Model) answer(d string) tea.Cmd {
	if ok, why := needEntry(m); !ok {
		return m.notify(toastInfo, why)
	}
	e := m.selected()
	if e.agent.Status() != agent.StatusWaiting {
		return m.notify(toastInfo, "not waiting")
	}
	if l := m.layout(); l.single && !m.showOutput {
		m.showOutput = true // show the question before answering it
		return nil
	}
	n := menuOptions(e.agent.Snapshot())
	if n == 0 || int(d[0]-'0') > n {
		return m.notify(toastInfo, "no option "+d)
	}
	e.agent.Press(d)
	return m.notify(toastSuccess, "sent "+d)
}

// startDelete begins the 5-second undoable delete of the selected worktree.
// There's no confirmation step: the countdown is the safety net.
func (m *Model) startDelete() tea.Cmd {
	e := m.selected()
	if e == nil {
		return nil
	}
	m.toastSeq++
	m.pendingDelete = &pendingDeleteState{wtPath: e.wt.Path, branch: e.wt.Branch, ag: e.agent, secsLeft: 5, id: m.toastSeq}
	id := m.pendingDelete.id
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return deleteCountdownMsg{id: id, secsLeft: 4} })
}

// defaultBase is the branch new worktrees start from: the main worktree's.
func (m *Model) defaultBase() string {
	for _, e := range m.entries {
		if e.wt.IsMain && e.wt.Branch != "" {
			return e.wt.Branch
		}
	}
	return "main"
}

func (m *Model) startRun() tea.Cmd {
	if len(m.entries) == 0 {
		return nil
	}
	agents := m.cfg.ResolvedAgents()
	if len(agents) == 1 {
		return m.runAgentWithProfile(agents[0])
	}
	m.pickerAgents = agents
	m.pickerCursor = 0
	m.mode = modeAgentPicker
	return nil
}

func (m *Model) enterInput(md mode, defaultVal string) {
	m.mode = md
	m.input.Reset()
	m.input.SetValue(defaultVal)
	m.input.CursorEnd()
	// No placeholders: the terminal cursor sits on a placeholder's first letter,
	// which reads as text already typed.
	m.input.Placeholder = ""
	m.input.Focus()
}

func branchLabel(wt worktree.Worktree) string {
	if wt.Branch != "" {
		return wt.Branch
	}
	return baseName(wt.Path)
}

func baseName(p string) string {
	p = strings.TrimRight(p, "/")
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}

func (m *Model) resizePanels() {
	l := m.layout()
	m.outputVP.Width = max(1, l.outputContentW)
	m.outputVP.Height = max(1, l.outputBodyH)
	m.syncOutputViewport()
	if m.mode == modeDiff {
		m.syncDiffViewport()
	}
	if m.mode == modeHelp {
		m.syncGuide()
	}
}

func (m *Model) syncDiffViewport() {
	l := m.diffLayout()
	keepOffset := -1
	if m.diffFileVP.Width == l.patchContentW && m.diffFileVP.Height == l.patchBodyH {
		keepOffset = m.diffFileVP.YOffset
	}
	m.diffFileVP = viewport.New(max(1, l.patchContentW), max(1, l.patchBodyH))

	m.diffLines = nil
	if len(m.diffFiles) == 0 {
		return
	}
	if m.diffCursor >= len(m.diffFiles) {
		m.diffCursor = len(m.diffFiles) - 1
	}

	f := m.diffFiles[m.diffCursor]
	if f.Patch != "" {
		m.diffLines = strings.Split(stripDiffHeader(f.Patch), "\n")
	}
	m.diffFileVP.SetContent(emptyLines(len(m.diffLines)))
	if keepOffset > 0 {
		m.diffFileVP.SetYOffset(keepOffset)
	}
}

// emptyLines is viewport content of n empty lines, for scrolling only.
func emptyLines(n int) string { return strings.Repeat("\n", max(0, n-1)) }

// visibleDiff draws the lines of the patch that are in view.
func (m *Model) visibleDiff() []string {
	if len(m.diffLines) == 0 {
		if m.diffFiles[m.diffCursor].IsBinary {
			return []string{m.st.muted.Render("Binary file changed")}
		}
		return []string{m.st.muted.Render("(no diff content)")}
	}
	top := m.diffFileVP.YOffset
	end := min(len(m.diffLines), top+m.diffFileVP.Height)
	out := make([]string, 0, end-top)
	for _, l := range m.diffLines[top:end] {
		out = append(out, cutLine(colorDiffLine(l, m.theme), m.diffFileVP.Width))
	}
	return out
}

func (m *Model) syncOutputViewport() {
	snap, status := "", agent.StatusIdle
	if e := m.selected(); e != nil {
		snap, status = e.agent.Snapshot(), e.agent.Status()
	}
	follow := m.outputVP.AtBottom()
	if snap != m.outputSnap {
		clean, _ := cleanSnapshot(snap)
		m.outputSnap, m.outputLines = snap, nil
		if clean != "" {
			m.outputLines = strings.Split(clean, "\n")
		}
	}
	// An agent that crashed ends with how it exited, like a terminal would show.
	m.outputExit = ""
	n := len(m.outputLines)
	if n > 0 && status == agent.StatusError {
		_, exit := cleanSnapshot(snap)
		if m.outputExit = exitLabel(exit); m.outputExit != "" {
			n += 2 // a blank line, then the label
		}
	}
	m.outputVP.SetContent(emptyLines(n))
	if follow {
		m.outputVP.GotoBottom()
	}
}

// visibleOutput draws the lines of the selected agent's output that are in view.
func (m *Model) visibleOutput() []string {
	top := m.outputVP.YOffset
	end := top + m.outputVP.Height
	out := m.renderOutput(m.outputLines, min(top, len(m.outputLines)), min(end, len(m.outputLines)), m.outputVP.Width)
	if last := len(m.outputLines) + 1; m.outputExit != "" && last < end {
		for len(out) < last-top {
			out = append(out, "")
		}
		out = append(out, m.st.muted.Render(m.outputExit))
	}
	return out
}

// renderOutput colours lines[from:to] for the theme and cuts them to w cells.
// Each line stands alone: a style still open from the line above is set again.
func (m *Model) renderOutput(lines []string, from, to, w int) []string {
	// Only what follows the last full reset can still be open at from.
	var open pen
	start := from
	for start > 0 {
		start--
		if strings.Contains(lines[start], "\x1b[0m") {
			break
		}
	}
	for _, l := range lines[start:from] {
		open.write(l)
	}

	out := make([]string, 0, to-from)
	for _, l := range lines[from:to] {
		styled := open.sequence() + l
		open.write(l)
		styled = strings.ReplaceAll(styled, "\t", "    ")
		switch m.outputColors {
		case outputColorModePlain:
			styled = m.st.fg.Render(ansi.Strip(styled))
		case outputColorModeAdaptive:
			if m.remapper == nil {
				m.remapper = newThemeRemapper(m.theme)
			}
			styled = m.remapper.line(styled)
		}
		out = append(out, cutLine(styled, w))
	}
	return out
}

func resolveOutputColorMode(cfg *config.Config, t Theme) outputColorMode {
	if cfg != nil {
		switch cfg.OutputColors {
		case string(outputColorModePlain):
			return outputColorModePlain
		case string(outputColorModePreserve):
			return outputColorModePreserve
		case string(outputColorModeAdaptive):
			return outputColorModeAdaptive
		}
	}
	if noColorRequested() {
		return outputColorModePlain
	}
	// When Canopy paints the theme's background, agent colours are mapped into
	// the theme too; with the terminal's own background they're left alone.
	if cfg != nil && cfg.TerminalBackground && t.Dark {
		return outputColorModePreserve
	}
	return outputColorModeAdaptive
}

// paneDeadRe matches the line tmux prints in a pane whose process exited
// (remain-on-exit), e.g. "Pane is dead (status 1, Sat Nov 28 02:49:16 2026)".
var paneDeadRe = regexp.MustCompile(`^Pane is dead \(([^,)]*)`)

// cleanSnapshot drops tmux's "Pane is dead" line and the blank pane rows above
// it, and returns how the process ended ("status 1", "signal 9") if it did.
func cleanSnapshot(snapshot string) (string, string) {
	exit := ""
	rest := snapshot
	for range 3 {
		i := strings.LastIndexByte(rest, '\n')
		if mm := paneDeadRe.FindStringSubmatch(ansi.Strip(rest[i+1:])); mm != nil {
			exit = strings.TrimSpace(mm[1])
			snapshot = rest[:max(i, 0)]
			break
		}
		if i < 0 {
			break
		}
		rest = rest[:i]
	}
	for snapshot != "" {
		i := strings.LastIndexByte(snapshot, '\n')
		if strings.TrimSpace(ansi.Strip(snapshot[i+1:])) != "" {
			break
		}
		snapshot = snapshot[:max(i, 0)]
	}
	return snapshot, exit
}

func (m *Model) bindAgentOnChange(wtPath string, ag *agent.Agent) {
	ag.SetOnChange(func() {
		if m.program != nil {
			m.program.Send(agentChangedMsg{wtPath: wtPath})
		}
	})
}

func (m *Model) indexByPath(path string) int {
	for i := range m.entries {
		if m.entries[i].wt.Path == path {
			return i
		}
	}
	return -1
}

func (m *Model) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if m.mode != modeNormal && m.mode != modeDiff {
		return m, nil
	}
	before := m.cursor
	l := m.layout()
	inList := msg.X < l.listW && (!l.single || !m.showOutput)
	scroll := &m.outputVP
	if m.mode == modeDiff {
		scroll = &m.diffFileVP
	}
	switch msg.Button {
	case tea.MouseButtonLeft:
		if msg.Action == tea.MouseActionRelease && inList {
			if idx := m.entryAtY(msg.Y); idx >= 0 {
				m.selectIndex(idx)
			}
		}
	case tea.MouseButtonWheelUp:
		if inList {
			m.moveCursor(-1)
		} else {
			scroll.ScrollUp(3)
		}
	case tea.MouseButtonWheelDown:
		if inList {
			m.moveCursor(1)
		} else {
			scroll.ScrollDown(3)
		}
	}
	if m.mode == modeDiff && m.cursor != before {
		return m, m.openDiff("") // the diff follows the selection
	}
	return m, nil
}
