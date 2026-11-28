package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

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
	return paintTheme(frame, m.theme)
}

func (m *Model) frame() string {
	l := m.layout()
	if l.tooSmall {
		msg := m.st.fg.Render("Window too small") + "\n" +
			m.st.muted.Render(fmt.Sprintf("%d×%d · needs %d×%d", m.width, m.height, minWidth, minHeight))
		return fitBlock(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, msg), m.width, m.height)
	}

	baseMode := m.mode
	switch m.mode {
	case modePalette, modeThemePicker, modeHelp:
		baseMode = m.paletteFrom
	}
	var base string
	if baseMode == modeDiff {
		base = m.renderDiff()
	} else {
		base = m.renderDashboard(l)
	}

	switch m.mode {
	case modeThemePicker:
		// No dimming: the point is to see the theme on the real UI.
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
	case modeNewWorktree, modeNewWorktreeBase, modeSendInput:
		return centerOverlay(m.dim(base), m.renderInputCard(), m.width, m.height, false)
	case modeConfirmDelete:
		return centerOverlay(m.dim(base), m.renderConfirmDeleteCard(), m.width, m.height, false)
	}
	return base
}

// ── Dashboard ────────────────────────────────────────────────────────────────

func (m *Model) renderDashboard(l layout) string {
	// The list shows every agent's state; the header counts only add something
	// when some rows are scrolled out of view.
	summary := ""
	if len(m.entries) > rowsPerPage(l.bodyH-1) || l.single && m.showOutput {
		summary = m.statusSummary()
	}
	header := m.renderHeader(m.repoName(), summary)
	var body string
	switch {
	case l.single && m.showOutput:
		body = m.renderOutputPane(l.outputW, l.bodyH)
	case l.single:
		body = m.renderList(l.listW, l.bodyH)
	default:
		body = lipgloss.JoinHorizontal(lipgloss.Top,
			m.renderList(l.listW, l.bodyH), m.divider(l.bodyH), m.renderOutputPane(l.outputW, l.bodyH))
	}
	return strings.Join([]string{header, body, m.footerGap(), m.renderFooter()}, "\n")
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
	gap := m.width - ansi.StringWidth(left) - ansi.StringWidth(right) - 2
	if gap < 2 {
		right, gap = "", 0
	}
	return fitLine(left+strings.Repeat(" ", max(0, gap))+right, m.width)
}

// statusSummary counts agents per state as symbols, e.g. "▲ 1   ● 2   ✓ 1".
func (m *Model) statusSummary() string {
	counts := map[agent.Status]int{}
	for _, e := range m.entries {
		counts[e.agent.Status()]++
	}
	var parts []string
	for _, s := range []agent.Status{agent.StatusWaiting, agent.StatusRunning, agent.StatusDone, agent.StatusError} {
		if n := counts[s]; n > 0 {
			parts = append(parts, m.st.stateStyle(s, false).Render(fmt.Sprintf("%s %d", stateIcon(s), n)))
		}
	}
	return strings.Join(parts, "   ")
}

// rowsPerPage is how many worktrees fit in h lines; each takes a line plus a spacer.
func rowsPerPage(h int) int { return max(1, h/2) }

// listTop is the screen row of the first worktree: header plus one blank row.
const listTop = 2

func (m *Model) renderList(w, h int) string {
	perPage := rowsPerPage(h - 1)
	if len(m.entries) > perPage {
		perPage = max(1, (h-2)/2) // leave room for "↓ N more"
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
		if i > m.worktreeScroll {
			lines = append(lines, "")
		}
		lines = append(lines, m.worktreeRow(i, w))
	}
	if len(m.entries) == 0 {
		lines = append(lines, "  "+m.st.muted.Render("No worktrees"))
	}
	if more := len(m.entries) - end; more > 0 {
		lines = append(lines, "", "  "+m.st.muted.Render(fmt.Sprintf("↓ %d more", more)))
	}
	return m.pane("", "", lines, w, h, 0)
}

// worktreeRow renders entry i as one line of exactly w cells: rail, state
// symbol, branch, and a badge on the right.
func (m *Model) worktreeRow(i, w int) string {
	e := m.entries[i]
	sel := i == m.cursor
	status := e.agent.Status()

	bg := lipgloss.NewStyle()
	fg := m.st.fg
	rail := " "
	if sel {
		bg, fg = m.st.selRow, m.st.selFg
		rail = m.st.selRail.Render("▌")
	}
	state := m.st.stateStyle(status, sel)

	badge := ""
	if m.pendingDelete != nil && m.pendingDelete.wtPath == e.wt.Path {
		badge = m.onRow(m.st.errorS, sel).Render(fmt.Sprintf("deleting %ds", m.pendingDelete.secsLeft))
	}

	branch := truncateMiddle(branchLabel(e.wt), max(1, w-6-ansi.StringWidth(badge)-1))
	line := rail + bg.Render(" ") + state.Render(stateIcon(status)) + bg.Render(" ") + fg.Render(branch)
	gap := w - ansi.StringWidth(line) - ansi.StringWidth(badge) - 2
	line += bg.Render(strings.Repeat(" ", max(1, gap))) + badge + bg.Render("  ")
	return m.st.selLine(fitLine(line, w), sel)
}

// onRow keeps a style readable on the selected row's background.
func (m *Model) onRow(s lipgloss.Style, sel bool) lipgloss.Style {
	if sel && !m.st.plain {
		return s.Background(m.st.selRow.GetBackground())
	}
	return s
}

func (m *Model) renderOutputPane(w, h int) string {
	e := m.selected()
	if e == nil || m.onlyMainIdle() {
		return m.pane("", "", []string{m.st.muted.Render("No agents yet")}, w, h, 2)
	}
	status := e.agent.Status()
	snap, exit := cleanSnapshot(e.agent.Snapshot())

	var body []string
	if snap == "" {
		body = m.emptyStateLines(e, exit)
	} else {
		body = strings.Split(m.outputVP.View(), "\n")
	}
	// Side by side, the selected row already names the agent and its state, so
	// the output has no title. Alone (narrow windows) it needs one.
	if !m.layout().single {
		return m.pane("", "", body, w, h, 2)
	}
	title := "  " + m.st.stateStyle(status, false).Render(stateIcon(status)) + " " + m.st.title.Render(branchLabel(e.wt))
	if code := exitLabel(exit); snap == "" && status == agent.StatusError && code != "" {
		title += m.st.muted.Render(" · " + code) // otherwise the output already ends with it
	}
	return m.pane(title, "", body, w, h, 2)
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

// short returns b with a footer label; the keys stay the same.
func short(b key.Binding, k, desc string) key.Binding {
	return key.NewBinding(key.WithKeys(b.Keys()...), key.WithHelp(k, desc))
}

// footerBindings are the 2–4 keys that matter right now; `? help` always follows.
func (m *Model) footerBindings() []key.Binding {
	k := m.keys
	base := m.mode
	if base == modePalette || base == modeThemePicker || base == modeHelp {
		base = m.paletteFrom
	}
	if base == modeDiff {
		return []key.Binding{short(k.DiffFocus, "tab", "switch"), short(k.DiffEdit, "e", "edit"), short(k.DiffClose, "esc", "back")}
	}
	e := m.selected()
	if e == nil {
		return []key.Binding{short(k.New, "n", "new")}
	}
	if pd := m.pendingDelete; pd != nil && pd.wtPath == e.wt.Path {
		return []key.Binding{short(k.Undo, "u", "undo delete")}
	}
	var bs []key.Binding
	switch e.agent.Status() {
	case agent.StatusWaiting:
		bs = append(bs, short(k.Send, "i", "reply"), short(k.Primary, "⏎", "attach"))
	case agent.StatusRunning:
		bs = append(bs, short(k.Primary, "⏎", "attach"), short(k.Kill, "x", "stop"))
	case agent.StatusDone, agent.StatusError:
		bs = append(bs, short(k.Run, "r", "rerun"), short(k.Diff, "d", "diff"))
	default:
		bs = append(bs, short(k.Primary, "⏎", "run"), short(k.New, "n", "new"))
	}
	if m.nextWaitingIndex() >= 0 && e.agent.Status() != agent.StatusWaiting {
		bs = append(bs, short(k.NextWaiting, "w", "next ▲"))
	}
	if m.layout().single {
		label := "output"
		if m.showOutput {
			label = "list"
		}
		bs = append(bs, short(k.SwitchPane, "tab", label))
	}
	return bs
}

func (m *Model) renderFooter() string {
	right := m.footerStatus()
	helpKey := m.st.key("?") + " " + m.st.keyDesc.Render("help")
	room := m.width - ansi.StringWidth(right) - ansi.StringWidth(helpKey) - 6
	left := "  " + m.shortHelp(m.footerBindings(), room)
	if left != "  " {
		left += "   "
	}
	left += helpKey
	gap := m.width - ansi.StringWidth(left) - ansi.StringWidth(right) - 2
	if gap < 1 {
		// Not enough room for both: the message wins; keys come back when it clears.
		left = "  " + helpKey
		gap = m.width - ansi.StringWidth(left) - ansi.StringWidth(right) - 2
	}
	return fitLine(left+strings.Repeat(" ", max(1, gap))+right, m.width)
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
		w := ansi.StringWidth(item)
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
		rowShown := m.mode == modeNormal && (!m.layout().single || !m.showOutput)
		sel := m.selected()
		if rowShown && sel != nil && sel.wt.Path == pd.wtPath {
			return "" // the row counts down and the footer keys say u undo delete
		}
		if rowShown {
			return m.st.key("u") + " " + m.st.keyDesc.Render("undo delete")
		}
		return m.st.errorS.Render(fmt.Sprintf("deleting %s %ds", pd.branch, pd.secsLeft)) + "  " + m.st.key("u") + " " + m.st.keyDesc.Render("undo")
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

// ── Diff view ────────────────────────────────────────────────────────────────

func (m *Model) renderDiff() string {
	g := m.diffLayout()
	added, removed := 0, 0
	for _, f := range m.diffFiles {
		added += f.Added
		removed += f.Removed
	}
	summary := ""
	if len(m.diffFiles) > 0 {
		summary = m.st.success.Render(fmt.Sprintf("+%d", added)) + " " + m.st.errorS.Render(fmt.Sprintf("−%d", removed))
	}
	header := m.renderHeader(m.diffBranch, summary)
	body := lipgloss.JoinHorizontal(lipgloss.Top,
		m.renderDiffFileList(g.filesW, g.bodyH), m.divider(g.bodyH), m.renderDiffPatch(g.patchW, g.bodyH))
	return strings.Join([]string{header, body, m.footerGap(), m.renderFooter()}, "\n")
}

// paneTitle marks the focused pane with ▸ and the accent; the ▸ sits in the
// 2-cell margin so the title text lines up with the pane's content.
func (m *Model) paneTitle(s string, focused bool) string {
	if !focused {
		return "  " + m.st.muted.Render(s)
	}
	return m.st.accent.Render("▸ ") + m.st.accent.Bold(true).Render(s)
}

func (m *Model) renderDiffFileList(w, h int) string {
	bodyH := h - 3
	if m.diffCursor < m.diffFileScroll {
		m.diffFileScroll = m.diffCursor
	}
	if m.diffCursor >= m.diffFileScroll+bodyH {
		m.diffFileScroll = m.diffCursor - bodyH + 1
	}
	var lines []string
	for i := m.diffFileScroll; i < len(m.diffFiles) && len(lines) < bodyH; i++ {
		f := m.diffFiles[i]
		sel := i == m.diffCursor
		bg, fg, rail := lipgloss.NewStyle(), m.st.fg, " "
		if sel {
			bg, fg = m.st.selRow, m.st.selFg
			rail = m.st.selRail.Render("▌")
			if m.diffFocus == diffFocusPatch {
				rail = m.st.selRow.Render(" ")
			}
		}
		var iconStyle lipgloss.Style
		status := f.Status
		if status == "?" {
			status = "A" // untracked reads as added
		}
		switch status {
		case "A":
			iconStyle = m.st.success
		case "D":
			iconStyle = m.st.errorS
		case "R":
			iconStyle = m.st.info
		default:
			iconStyle = m.st.warn
		}
		var stat string
		switch {
		case f.IsBinary:
			stat = m.onRow(m.st.muted, sel).Render("bin")
		case f.Removed == 0:
			stat = m.onRow(m.st.success, sel).Render(fmt.Sprintf("+%d", f.Added))
		default:
			stat = m.onRow(m.st.success, sel).Render(fmt.Sprintf("+%d", f.Added)) + bg.Render(" ") +
				m.onRow(m.st.errorS, sel).Render(fmt.Sprintf("−%d", f.Removed))
		}
		name := f.Name
		if f.Status == "R" && f.OldName != "" {
			name = f.OldName + " → " + f.Name
		}
		name = truncateMiddle(name, max(1, w-6-ansi.StringWidth(stat)-2))
		line := rail + bg.Render(" ") + m.onRow(iconStyle, sel).Render(status) + bg.Render(" ") + fg.Render(name)
		gap := w - ansi.StringWidth(line) - ansi.StringWidth(stat) - 2
		line += bg.Render(strings.Repeat(" ", max(1, gap))) + stat + bg.Render("  ")
		lines = append(lines, m.st.selLine(fitLine(line, w), sel))
	}
	if len(m.diffFiles) == 0 {
		lines = []string{"  " + m.st.muted.Render("No changes")}
	}
	right := ""
	if len(m.diffFiles) > bodyH {
		right = m.st.muted.Render(fmt.Sprintf("%d/%d", m.diffCursor+1, len(m.diffFiles)))
	}
	title := m.paneTitle(fmt.Sprintf("Files %d", len(m.diffFiles)), m.diffFocus == diffFocusFiles)
	return m.pane(title, right, lines, w, h, 0)
}

func (m *Model) renderDiffPatch(w, h int) string {
	name, right := "", ""
	if len(m.diffFiles) > 0 && m.diffCursor < len(m.diffFiles) {
		name = m.diffFiles[m.diffCursor].Name
		if m.diffFileVP.TotalLineCount() > m.diffFileVP.Height {
			right = m.st.muted.Render(fmt.Sprintf("%d%%", int(m.diffFileVP.ScrollPercent()*100)))
		}
	}
	// One column of air after the divider, so ▸ never touches it.
	title := " " + m.paneTitle(truncateMiddle(name, max(8, w-12)), m.diffFocus == diffFocusPatch)
	lines := strings.Split(m.diffFileVP.View(), "\n")
	return m.pane(title, right, lines, w, h, 3)
}

// ── Text helpers ─────────────────────────────────────────────────────────────

func truncateMiddle(s string, maxWidth int) string {
	if maxWidth <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= maxWidth {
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
		rw := lipgloss.Width(string(r))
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
		rw := lipgloss.Width(string(runes[start-1]))
		if width+rw > maxWidth {
			break
		}
		start--
		width += rw
	}
	return string(runes[start:])
}
