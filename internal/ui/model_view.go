package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"

	"github.com/isacssw/canopy/internal/agent"
)

func (m *Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	return m.paint(m.frame())
}

// paint applies the theme background unless colour is off or the user keeps
// the terminal's own background.
func (m *Model) paint(frame string) string {
	if m.st.plain || (m.cfg != nil && m.cfg.TerminalBackground) {
		return frame
	}
	if m.painter == nil {
		m.painter = newPainter(m.theme)
	}
	return m.painter.paint(frame)
}

func (m *Model) frame() string {
	l := m.layout()
	if l.tooSmall {
		msg := m.st.fg.Render("Window too small") + "\n" +
			m.st.muted.Render(fmt.Sprintf("%d×%d · needs %d×%d", m.width, m.height, minWidth, minHeight))
		return fitBlock(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, msg), m.width, m.height)
	}

	base := m.renderDashboard(l)
	switch m.mode {
	case modeThemePicker:
		// Bottom right, where agent output is usually empty, so the live preview
		// isn't cut mid-word; one column of air on its left.
		card := lipgloss.NewStyle().PaddingLeft(1).Render(m.renderThemeCard())
		top := max(1, m.height-lipgloss.Height(card)-2)
		return overlay(base, card, max(0, m.width-lipgloss.Width(card)-1), top)
	case modeHelp:
		return centerOverlay(m.dim(base), m.renderGuideCard(), m.width, m.height, false)
	case modePalette:
		return centerOverlay(m.dim(base), m.renderPaletteCard(), m.width, m.height, true)
	case modeAgentPicker:
		return centerOverlay(m.dim(base), m.renderAgentPickerCard(), m.width, m.height, false)
	}
	return base
}

// ── Dashboard ────────────────────────────────────────────────────────────────

// showingDiff reports whether the output pane shows the selected worktree's
// diff (also under an overlay opened from it).
func (m *Model) showingDiff() bool {
	return m.mode == modeDiff || (m.paletteFrom == modeDiff && (m.mode == modePalette || m.mode == modeHelp || m.mode == modeThemePicker))
}

func (m *Model) renderDashboard(l layout) string {
	// The body first: drawing the list settles its scroll, which the header's
	// hidden-waiting signal depends on.
	body := m.renderBody(l)
	return strings.Join([]string{m.renderHeader(m.headerContext(), m.hiddenWaiting()), body, m.footerGap(), m.renderFooter()}, "\n")
}

func (m *Model) renderBody(l layout) string {
	right := func(w, h int) []string {
		if m.showingDiff() {
			return m.renderDiffPane(w, h)
		}
		return m.renderOutputPane(w, h)
	}
	var rows []string
	switch {
	case l.single && (m.showOutput || m.showingDiff()):
		rows = right(l.outputW, l.bodyH)
	case l.single:
		rows = m.renderList(l.listW, l.bodyH)
	default:
		// Every row of a pane is exactly as wide as the pane, so rows line up. The
		// rule between the panes starts under the blank first row.
		rows = m.renderList(l.listW, l.bodyH)
		rule := " "
		for i, r := range right(l.outputW, l.bodyH) {
			rows[i] += rule + r
			if i == 0 {
				rule = m.st.subtle.Render("│")
			}
		}
	}
	return strings.Join(rows, "\n")
}

func (m *Model) headerContext() string {
	if m.showingDiff() && m.diffBranch != "" && m.layout().single {
		return m.repoName() + " · " + m.diffBranch // the list (and its selected row) is hidden
	}
	return m.repoName()
}

// footerGap is the blank row between the panes and the footer.
func (m *Model) footerGap() string { return strings.Repeat(" ", m.width) }

func (m *Model) repoName() string {
	if m.cfg != nil && m.cfg.RepoRoot != "" {
		return baseName(m.cfg.RepoRoot)
	}
	return ""
}

// renderHeader draws the top line: brand and context left, right on the right.
func (m *Model) renderHeader(context, right string) string {
	left := "  " + m.st.brand.Render("canopy")
	if context != "" {
		left += "  " + m.st.muted.Render(context)
	}
	gap := m.width - cells(left) - cells(right) - 2
	if gap < 2 {
		right, gap = "", 0
	}
	return fitLine(left+strings.Repeat(" ", max(0, gap))+right, m.width)
}

// hiddenWaiting is the header's only signal: "▲ 2  w" when agents are waiting
// somewhere you can't see (scrolled out of the list, or the list is hidden).
// When every waiting row is on screen, its ▲ says it already.
func (m *Model) hiddenWaiting() string {
	n := 0
	for i, e := range m.entries {
		// The selected agent is on screen even when only its output is.
		if e.agent.Status() == agent.StatusWaiting && !m.rowVisible(i) && i != m.cursor {
			n++
		}
	}
	if n == 0 {
		return ""
	}
	return m.st.warn.Render(fmt.Sprintf("%s %d", stateIcon(agent.StatusWaiting), n)) + "  " + m.st.key(m.keys.NextWaiting.Help().Key)
}

// listTop is the screen row of the first worktree: header plus one blank row.
const listTop = 2

func (m *Model) renderList(w, h int) []string {
	perPage := max(1, h-1) // one line per worktree under the pane's blank row
	if len(m.entries) > perPage {
		perPage = max(1, h-2) // leave room for "↓ N more"
	}
	m.listPerPage = perPage
	if m.cursor < m.worktreeScroll {
		m.worktreeScroll = m.cursor
	}
	if m.cursor >= m.worktreeScroll+perPage {
		m.worktreeScroll = m.cursor - perPage + 1
	}
	m.worktreeScroll = max(0, min(m.worktreeScroll, len(m.entries)-perPage))

	var lines []string
	end := min(len(m.entries), m.worktreeScroll+perPage)
	for i := m.worktreeScroll; i < end; i++ {
		lines = append(lines, m.worktreeRow(i, w))
	}
	if len(m.entries) == 0 {
		lines = append(lines, "  "+m.st.muted.Render("No worktrees"))
	}
	if more := len(m.entries) - end; more > 0 {
		lines = append(lines, "  "+m.st.muted.Render(fmt.Sprintf("↓ %d more", more)))
	}
	return m.pane("", lines, w, h, 0)
}

// rowKey is everything a worktree row shows.
type rowKey struct {
	branch   string
	status   agent.Status
	selected bool
	deleting bool
	secsLeft int // while deleting
	w        int
}

// worktreeRow renders entry i as one line of exactly w cells: rail, state
// symbol, branch, and a badge on the right. Rows rarely change between frames,
// so drawn ones are kept.
func (m *Model) worktreeRow(i, w int) string {
	e := m.entries[i]
	k := rowKey{branch: branchLabel(e.wt), status: e.agent.Status(), selected: i == m.cursor, w: w}
	if m.pendingDelete != nil && m.pendingDelete.wtPath == e.wt.Path {
		k.deleting, k.secsLeft = true, m.pendingDelete.secsLeft
	}
	row, ok := m.rows[k]
	if !ok {
		if len(m.rows) >= 1024 {
			clear(m.rows)
		}
		row = m.drawRow(k)
		m.rows[k] = row
	}
	return row
}

func (m *Model) drawRow(k rowKey) string {
	w, sel := k.w, k.selected
	bg := lipgloss.NewStyle()
	fg := m.st.fg
	rail := " "
	if sel {
		bg, fg = m.st.selRow, m.st.selFg
		rail = m.st.selRail.Render("▌")
	}
	state := m.st.stateStyle(k.status, sel)

	badge := ""
	if k.deleting {
		// The row turns red and counts down; the footer has the undo key.
		badge = m.onRow(m.st.errorS, sel).Render(fmt.Sprintf("%ds", k.secsLeft))
		fg = m.onRow(m.st.errorS, sel)
	}

	room := w - 5 // rail, space, symbol, space, and one cell before the divider
	if badge != "" {
		room -= cells(badge) + 2
	}
	branch := truncateMiddle(k.branch, max(1, room))
	line := rail + bg.Render(" ") + state.Render(stateIcon(k.status)) + bg.Render(" ") + fg.Render(branch)
	if badge != "" {
		gap := w - cells(line) - cells(badge) - 1
		line += bg.Render(strings.Repeat(" ", max(1, gap))) + badge
	}
	if n := cells(line); n < w {
		line += bg.Render(strings.Repeat(" ", w-n))
	}
	return m.st.selLine(fitLine(line, w), sel)
}

// onRow keeps a style readable on the selected row's background.
func (m *Model) onRow(s lipgloss.Style, sel bool) lipgloss.Style {
	if sel && !m.st.plain {
		return s.Background(m.st.selRow.GetBackground())
	}
	return s
}

func (m *Model) renderOutputPane(w, h int) []string {
	e := m.selected()
	if e == nil || m.onlyMainIdle() {
		return m.pane("", []string{m.st.muted.Render("No agents yet")}, w, h, 2)
	}
	status := e.agent.Status()
	snap, exit := cleanSnapshot(e.agent.Snapshot())

	var body []string
	if snap == "" {
		body = m.emptyStateLines(e, exit)
	} else {
		body = m.visibleOutput()
	}
	// Side by side, the selected row already names the agent and its state, so
	// the output has no title. Alone (narrow windows) it needs one.
	if !m.layout().single {
		return m.pane("", body, w, h, 2)
	}
	title := "  " + m.st.stateStyle(status, false).Render(stateIcon(status)) + " " + m.st.title.Render(branchLabel(e.wt))
	if code := exitLabel(exit); snap == "" && status == agent.StatusError && code != "" {
		title += m.st.muted.Render(" · " + code) // otherwise the output already ends with it
	}
	return m.pane(title, body, w, h, 2)
}

func (m *Model) onlyMainIdle() bool {
	return len(m.entries) == 1 && m.entries[0].wt.IsMain && m.entries[0].agent.Status() == agent.StatusIdle &&
		m.entries[0].agent.Snapshot() == ""
}

// exitLabel turns tmux's "status 1" / "signal 9" into "exit 1" / "signal 9".
func exitLabel(exit string) string {
	switch {
	case exit == "", exit == "status 0":
		return ""
	case strings.HasPrefix(exit, "status "):
		return "exit " + strings.TrimPrefix(exit, "status ")
	}
	return exit
}

// emptyStateLines is one quiet line where output would start; the keys for it
// are in the footer.
func (m *Model) emptyStateLines(e *entry, exit string) []string {
	switch e.agent.Status() {
	case agent.StatusRunning, agent.StatusWaiting:
		return []string{m.st.muted.Render("Starting…")}
	case agent.StatusDone:
		return []string{m.st.muted.Render("Finished")}
	case agent.StatusError:
		if code := exitLabel(exit); code != "" {
			return []string{m.st.errorS.Render("Exited · " + code)}
		}
		return []string{m.st.muted.Render("Exited")}
	default:
		return []string{m.st.muted.Render("No agent running")}
	}
}

// ── Footer ───────────────────────────────────────────────────────────────────

// as gives b a different label for one context (⏎ is "attach" or "run").
func as(b key.Binding, label string) key.Binding {
	return key.NewBinding(key.WithKeys(b.Keys()...), key.WithHelp(b.Help().Key, label))
}

// footerBindings are the 2–4 keys that matter right now, each with its one
// label from the keymap; `? help` always follows.
func (m *Model) footerBindings() []key.Binding {
	k := m.keys
	e := m.selected()
	deleting := e != nil && m.pendingDelete != nil && m.pendingDelete.wtPath == e.wt.Path
	if deleting {
		return []key.Binding{k.Undo}
	}
	if m.showingDiff() {
		var bs []key.Binding
		if len(m.diffFiles) > 1 {
			bs = append(bs, k.DiffFile)
		}
		if len(m.diffFiles) > 0 {
			bs = append(bs, k.DiffEdit)
		}
		bs = append(bs, k.DiffClose)
		if e != nil && !e.wt.IsMain && m.pendingDelete == nil {
			bs = append(bs, k.Delete) // review leads straight to clean-up
		}
		return bs
	}
	if e == nil {
		return []key.Binding{k.New}
	}
	var bs []key.Binding
	narrowList := m.layout().single && !m.showOutput
	if narrowList {
		bs = append(bs, as(k.SwitchPane, "output")) // what the keys below act on is hidden
	}
	switch e.agent.Status() {
	case agent.StatusWaiting:
		if n := menuOptions(e.agent.Snapshot()); n > 0 && !narrowList {
			// Show the real range of the menu ("1–3"), same label.
			bs = append(bs, key.NewBinding(key.WithKeys(k.Answer.Keys()...), key.WithHelp(fmt.Sprintf("1–%d", n), k.Answer.Help().Desc)))
		}
		bs = append(bs, k.Send, as(k.Primary, "attach"))
		// Chain to the next question, unless the header already points there.
		if m.nextWaitingIndex() >= 0 && m.hiddenWaiting() == "" {
			bs = append(bs, k.NextWaiting)
		}
	case agent.StatusRunning:
		bs = append(bs, as(k.Primary, "attach"), k.Diff)
	case agent.StatusDone:
		bs = append(bs, k.Diff, as(k.Primary, "run")) // review first
	case agent.StatusError:
		bs = append(bs, as(k.Primary, "run"), k.Diff)
	default:
		if e.wt.IsMain {
			bs = append(bs, k.New, as(k.Primary, "run"))
		} else {
			bs = append(bs, as(k.Primary, "run"), k.New)
		}
	}
	if m.layout().single && m.showOutput {
		bs = append(bs, as(k.SwitchPane, "list"))
	}
	return bs
}

func (m *Model) renderFooter() string {
	if p := m.renderPrompt(); p != "" {
		return p
	}
	right := m.footerStatus()
	helpKey := m.st.key(m.keys.Help.Help().Key) + " " + m.st.keyDesc.Render(m.keys.Help.Help().Desc)
	room := m.width - cells(right) - cells(helpKey) - 6
	left := "  " + m.shortHelp(m.footerBindings(), room)
	if left != "  " {
		left += "   "
	}
	left += helpKey
	gap := m.width - cells(left) - cells(right) - 2
	if gap < 1 {
		// Not enough room for both: the message wins; keys come back when it clears.
		left = "  " + helpKey
		gap = m.width - cells(left) - cells(right) - 2
	}
	return fitLine(left+strings.Repeat(" ", max(1, gap))+right, m.width)
}

// renderPrompt is the footer as a one-line input (new worktree, reply), so the
// dashboard and the agent's question stay in view. "" when no prompt is open.
func (m *Model) renderPrompt() string {
	var label, keys string
	switch m.mode {
	case modeNewWorktree:
		label = "new worktree from " + m.defaultBase()
		keys = m.hints("⏎", "create", "tab", "base", "esc", "cancel")
	case modeNewWorktreeBase:
		label = m.newBranch + " from"
		keys = m.hints("⏎", "create", "esc", "back")
	case modeSendInput:
		label = "reply"
		if e := m.selected(); e != nil {
			label = "reply to " + truncateMiddle(branchLabel(e.wt), max(8, m.width/4))
		}
		keys = m.hints("⏎", "send", "esc", "cancel")
	default:
		return ""
	}
	head := "  " + m.st.accent.Render(label) + " " + m.st.accent.Render("›") + " "
	// A steady input width, so the keys don't move while you type.
	room := m.width - cells(head) - cells(keys) - 6
	m.input.Width = max(4, min(room, 32))
	line := head + m.input.View() + "   " + keys
	return fitLine(line, m.width)
}

// shortHelp renders bindings as "key desc" pairs, in order, keeping only the
// ones that fit in width. (Bubbles' help.ShortHelpView can overflow its width,
// which would wrap the footer.)
func (m *Model) shortHelp(bindings []key.Binding, width int) string {
	var b strings.Builder
	used := 0
	for _, kb := range bindings {
		item := m.st.key(kb.Help().Key) + " " + m.st.keyDesc.Render(kb.Help().Desc)
		if used > 0 {
			item = "   " + item
		}
		w := cells(item)
		if used+w > width {
			break
		}
		b.WriteString(item)
		used += w
	}
	return b.String()
}

// footerStatus is a warning, the delete undo key, the busy spinner or the
// latest message. The countdown itself is on the row being deleted.
func (m *Model) footerStatus() string {
	urgent := m.toast.text != "" && (m.toast.kind == toastWarn || m.toast.kind == toastError)
	if pd := m.pendingDelete; pd != nil && !urgent {
		rowShown := m.rowVisible(m.indexByPath(pd.wtPath))
		var parts []string
		if i := m.indexByPath(pd.wtPath); i >= 0 && isActive(m.entries[i].agent.Status()) {
			parts = append(parts, m.st.warn.Render("stops its agent"))
		}
		if !rowShown {
			parts = append(parts, m.st.errorS.Render(fmt.Sprintf("deleting %s %ds", truncateMiddle(pd.branch, max(8, m.width/4)), pd.secsLeft)))
		}
		// The footer keys already say u undo when the deleting worktree is selected.
		if sel := m.selected(); sel == nil || sel.wt.Path != pd.wtPath {
			parts = append(parts, m.st.key("u")+" "+m.st.keyDesc.Render("undo"))
		}
		return strings.Join(parts, "   ")
	}
	if m.busy != "" {
		sp := "…"
		if !m.reduceMotion {
			sp = m.spinner.View()
		}
		return sp + " " + m.st.muted.Render(m.busy)
	}
	if m.toast.text == "" {
		outputShown := !m.layout().single || m.showOutput
		if m.mode == modeNormal && outputShown && m.selected() != nil && m.selected().agent.Snapshot() != "" && !m.outputVP.AtBottom() {
			return m.st.warn.Render(fmt.Sprintf("↑ %d%%", int(m.outputVP.ScrollPercent()*100))) + "  " +
				m.st.key("G") + " " + m.st.keyDesc.Render("live")
		}
		return ""
	}
	text := truncateMiddle(m.toast.text, max(10, m.width-20))
	switch m.toast.kind {
	case toastError:
		return m.st.errorS.Render("✗ " + text)
	case toastWarn:
		return m.st.warn.Render("▲ " + text)
	case toastSuccess:
		return m.st.success.Render("✓ " + text)
	default:
		return m.st.muted.Render(text)
	}
}

// ── Diff (in the output pane) ────────────────────────────────────────────────

// renderDiffPane shows the selected worktree's diff where its output was: up
// to three files (the selected one marked), then the patch.
func (m *Model) renderDiffPane(w, h int) []string {
	if len(m.diffFiles) == 0 {
		return m.pane("", []string{m.st.muted.Render("No changes")}, w, h, 2)
	}
	var lines []string
	start := 0
	if m.diffCursor >= maxDiffFileRows {
		start = m.diffCursor - maxDiffFileRows + 1
	}
	end := min(len(m.diffFiles), start+maxDiffFileRows)
	for i := start; i < end; i++ {
		f := m.diffFiles[i]
		mark, ns := "  ", m.st.muted
		if i == m.diffCursor {
			mark, ns = m.st.accent.Render("▸ "), m.st.fg
		}
		stat := m.st.success.Render(fmt.Sprintf("+%d", f.Added))
		if f.Removed > 0 {
			stat += " " + m.st.errorS.Render(fmt.Sprintf("−%d", f.Removed))
		}
		if f.IsBinary {
			stat = m.st.muted.Render("bin")
		}
		name := f.Name
		if f.Status == "R" && f.OldName != "" {
			name = f.OldName + " → " + f.Name
		}
		name = truncateMiddle(name, max(8, w-12-cells(stat)))
		lines = append(lines, mark+ns.Render(name)+"  "+stat)
	}
	if rest := len(m.diffFiles) - (end - start); rest > 0 {
		lines = append(lines, m.st.muted.Render(fmt.Sprintf("  %d of %d files", m.diffCursor+1, len(m.diffFiles))))
	}
	lines = append(lines, "")
	lines = append(lines, m.visibleDiff()...)
	return m.pane("", lines, w, h, 2)
}

// ── Text helpers ─────────────────────────────────────────────────────────────

func truncateMiddle(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if cells(s) <= maxWidth {
		return s
	}
	const ellipsis = "…"
	if maxWidth == 1 {
		return ellipsis
	}
	remaining := maxWidth - 1
	leftW := remaining / 2
	rightW := remaining - leftW
	return takePrefixWidth(s, leftW) + ellipsis + takeSuffixWidth(s, rightW)
}

func takePrefixWidth(s string, maxWidth int) string {
	if maxWidth <= 0 || s == "" {
		return ""
	}
	var b strings.Builder
	width := 0
	for _, r := range s {
		rw := cells(string(r))
		if width+rw > maxWidth {
			break
		}
		b.WriteRune(r)
		width += rw
	}
	return b.String()
}

func takeSuffixWidth(s string, maxWidth int) string {
	if maxWidth <= 0 || s == "" {
		return ""
	}
	runes := []rune(s)
	width := 0
	start := len(runes)
	for start > 0 {
		rw := cells(string(runes[start-1]))
		if width+rw > maxWidth {
			break
		}
		start--
		width += rw
	}
	return string(runes[start:])
}
