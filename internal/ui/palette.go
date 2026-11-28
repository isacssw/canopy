package ui

import (
	"sort"
	"strings"
	"unicode"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/isacssw/canopy/internal/agent"
)

// command is one action. Dashboard keys and the command palette both run
// commands from the same table, so a key and its palette entry always do the
// same thing and report the same reason when they can't.
type command struct {
	title string
	key   key.Binding // zero for palette-only commands
	// avail reports whether the command applies now, and if not, why.
	avail func(m *Model) (bool, string)
	run   func(m *Model) tea.Cmd
	// where the command applies: the dashboard (default), the diff view, or both.
	where scope
}

type scope int

const (
	inDash scope = 1 << iota
	inDiff
	everywhere = inDash | inDiff
)

func (c command) in(s scope) bool {
	w := c.where
	if w == 0 {
		w = inDash
	}
	return w&s != 0
}

func always(*Model) (bool, string) { return true, "" }

func needEntry(m *Model) (bool, string) {
	if len(m.entries) == 0 {
		return false, "no worktree"
	}
	if pd := m.pendingDelete; pd != nil && pd.wtPath == m.selected().wt.Path {
		return false, "deleting · u undo"
	}
	return true, ""
}

// canRun reports whether an agent can start in the selected worktree.
func canRun(m *Model) (bool, string) {
	if ok, why := needEntry(m); !ok {
		return ok, why
	}
	if isActive(m.selected().agent.Status()) {
		return false, "already running"
	}
	return true, ""
}

func (m *Model) commands() []command {
	k := m.keys
	cmds := []command{
		{title: "Reply to waiting agent", key: k.Send, avail: func(m *Model) (bool, string) {
			if ok, why := needEntry(m); !ok {
				return ok, why
			}
			switch m.selected().agent.Status() {
			case agent.StatusWaiting:
			case agent.StatusRunning:
				return false, "not waiting"
			case agent.StatusDone:
				return false, "finished"
			case agent.StatusError:
				return false, "agent exited"
			default:
				return false, "no agent"
			}
			return true, ""
		}, run: func(m *Model) tea.Cmd {
			m.enterInput(modeSendInput, "")
			return nil
		}},
		{title: "Run agent", key: k.Run, avail: canRun, run: func(m *Model) tea.Cmd { return m.startRun() }},
		{title: "Attach to agent", key: k.Attach, avail: func(m *Model) (bool, string) {
			if ok, why := needEntry(m); !ok {
				return ok, why
			}
			if m.selected().agent.SessionName() == "" {
				return false, "no agent"
			}
			return true, ""
		}, run: func(m *Model) tea.Cmd { return m.attachAgent() }},
		{title: "Stop agent", key: k.Kill, avail: func(m *Model) (bool, string) {
			if ok, why := needEntry(m); !ok {
				return ok, why
			}
			if !isActive(m.selected().agent.Status()) {
				return false, "no agent running"
			}
			return true, ""
		}, run: func(m *Model) tea.Cmd { return m.killAgent() }},
		{title: "Jump to next waiting agent", key: k.NextWaiting, avail: func(m *Model) (bool, string) {
			if m.nextWaitingIndex() < 0 {
				return false, "none waiting"
			}
			return true, ""
		}, run: func(m *Model) tea.Cmd {
			m.selectIndex(m.nextWaitingIndex())
			return nil
		}},
		{title: "Review diff", key: k.Diff, avail: needEntry, run: func(m *Model) tea.Cmd { return m.openDiff("") }},
		{title: "Open worktree in editor", key: k.Open, where: everywhere, avail: needEntry, run: func(m *Model) tea.Cmd {
			return m.openEditor(editorTarget{Dir: m.selected().wt.Path})
		}},
		{title: "Edit file at change", key: k.DiffEdit, where: inDiff, avail: func(m *Model) (bool, string) {
			if ok, why := needEntry(m); !ok {
				return ok, why
			}
			if len(m.diffFiles) == 0 {
				return false, "no changes"
			}
			return true, ""
		}, run: func(m *Model) tea.Cmd { return m.openDiffFileInEditor() }},
		{title: "Back to agents", key: k.DiffClose, where: inDiff, avail: always, run: func(m *Model) tea.Cmd {
			m.mode = modeNormal
			return nil
		}},
		{title: "New worktree", key: k.New, avail: always, run: func(m *Model) tea.Cmd {
			m.enterInput(modeNewWorktree, "")
			return nil
		}},
		{title: "Delete worktree", key: k.Delete, where: everywhere, avail: func(m *Model) (bool, string) {
			if ok, why := needEntry(m); !ok {
				return ok, why
			}
			if m.pendingDelete != nil {
				return false, "one delete at a time"
			}
			if m.selected().wt.IsMain {
				return false, "main can't be deleted"
			}
			return true, ""
		}, run: func(m *Model) tea.Cmd { return m.startDelete() }},
		{title: "Refresh worktrees", key: k.Refresh, avail: always, run: func(m *Model) tea.Cmd { return m.refreshWorktrees() }},
		{title: "Change theme…", key: k.Theme, where: everywhere, avail: always, run: func(m *Model) tea.Cmd {
			m.openThemePicker()
			return nil
		}},
		{title: "Open guide", key: k.Help, where: everywhere, avail: always, run: func(m *Model) tea.Cmd {
			m.openGuide()
			return nil
		}},
		{title: "Quit (agents keep running)", key: k.Quit, avail: always, run: func(m *Model) tea.Cmd {
			if m.pendingDelete != nil && !m.quitArmed {
				m.quitArmed = true
				return m.notify(toastWarn, "delete pending · q again quits and cancels it")
			}
			return tea.Quit
		}},
	}
	// One entry per extra agent profile, so a profile is reachable without the picker.
	if m.cfg != nil {
		if profiles := m.cfg.ResolvedAgents(); len(profiles) > 1 {
			for _, p := range profiles {
				p := p
				cmds = append(cmds, command{title: "Run agent: " + p.Name, avail: canRun,
					run: func(m *Model) tea.Cmd { return m.runAgentWithProfile(p) }})
			}
		}
	}
	return cmds
}

// dispatchKey runs the dashboard command bound to msg. It returns handled=false
// when no command uses the key. A command that doesn't apply says why instead of
// doing nothing.
func (m *Model) dispatchKey(msg tea.KeyMsg, fromDiff bool) (tea.Cmd, bool) {
	where := inDash
	if fromDiff {
		where = inDiff
	}
	for _, c := range m.commands() {
		if !c.in(where) {
			continue
		}
		if len(c.key.Keys()) == 0 || !key.Matches(msg, c.key) {
			continue
		}
		if ok, why := c.avail(m); !ok {
			return m.notify(toastInfo, why), true
		}
		return c.run(m), true
	}
	return nil, false
}

// ── Palette state ───────────────────────────────────────────────────────────

type paletteItem struct {
	cmd     command
	score   int
	matches []int // rune indexes of the title that matched the query
	ok      bool
	reason  string
}

// filterCommands ranks cmds against query with fuzzy subsequence matching.
// Available commands come before unavailable ones at equal score.
func (m *Model) filterCommands(query string, fromDiff bool) []paletteItem {
	var items []paletteItem
	where := inDash
	if fromDiff {
		where = inDiff
	}
	for i, c := range m.commands() {
		if !c.in(where) {
			continue
		}
		// Search the label shown (Reply, Diff, Editor…) and the longer
		// description behind it (Review diff, Open worktree in editor…).
		score, idx, ok := fuzzyMatch(query, m.commandTitle(c))
		if !ok {
			if score, _, ok = fuzzyMatch(query, c.title); ok {
				idx = nil
			}
		}
		if !ok {
			continue
		}
		avail, why := c.avail(m)
		// Keep table order as the tie-break so the default list reads naturally.
		items = append(items, paletteItem{cmd: c, score: score*1000 - i, matches: idx, ok: avail, reason: why})
	}
	sort.SliceStable(items, func(a, b int) bool {
		if items[a].ok != items[b].ok && strings.TrimSpace(query) == "" {
			return items[a].ok
		}
		return items[a].score > items[b].score
	})
	return items
}

// fuzzyMatch reports whether every rune of query appears in target in order
// (case-insensitive), with a score that favours consecutive runs and matches at
// word starts, and the matched rune positions for highlighting.
func fuzzyMatch(query, target string) (int, []int, bool) {
	q := []rune(strings.ToLower(strings.TrimSpace(query)))
	if len(q) == 0 {
		return 0, nil, true
	}
	t := []rune(target)
	lower := []rune(strings.ToLower(target))
	var idx []int
	score := 0
	qi := 0
	prev := -2
	for ti := 0; ti < len(lower) && qi < len(q); ti++ {
		if q[qi] == ' ' {
			qi++
			if qi == len(q) {
				break
			}
		}
		if lower[ti] != q[qi] {
			continue
		}
		s := 1
		if ti == prev+1 {
			s += 3
		}
		if ti == 0 || !unicode.IsLetter(t[ti-1]) {
			s += 4
		}
		score += s
		idx = append(idx, ti)
		prev = ti
		qi++
	}
	if qi < len(q) {
		return 0, nil, false
	}
	return score, idx, true
}
