package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/isacssw/canopy/internal/agent"
)

// card renders lines in a bordered overlay whose content is w cells wide.
func (m *Model) card(lines []string, w int) string {
	return m.st.card.Render(fitBlock(strings.Join(lines, "\n"), w, len(lines)))
}

// cardWidth is the content width for a card of at most want cells.
func (m *Model) cardWidth(want int) int {
	return max(20, min(want, m.width-8))
}

// keys renders "k desc · k desc" hints for a card.
func (m *Model) hints(parts ...string) string {
	var out []string
	for i := 0; i+1 < len(parts); i += 2 {
		out = append(out, m.st.key(parts[i])+" "+m.st.muted.Render(parts[i+1]))
	}
	return strings.Join(out, "   ")
}

// ── Guide (`?`) ──────────────────────────────────────────────────────────────

func (m *Model) guideWidth() int { return m.cardWidth(80) }

// guideLines is the guide's scrollable content, w cells wide.
func (m *Model) guideLines(w int) []string {
	arrow := m.st.subtle.Render(" → ")
	loop := m.st.key("n") + " " + m.st.muted.Render("worktree") + arrow +
		m.st.key("⏎") + " " + m.st.muted.Render("agent") + arrow +
		m.st.warn.Render(stateIcon(agent.StatusWaiting)) + " " + m.st.muted.Render("needs you") + arrow +
		m.st.key("i") + m.st.muted.Render("/") + m.st.key("a") + " " + m.st.muted.Render("answer") + arrow +
		m.st.key("d") + " " + m.st.muted.Render("review")

	var states []string
	for _, s := range []agent.Status{agent.StatusIdle, agent.StatusRunning, agent.StatusWaiting, agent.StatusDone, agent.StatusError} {
		states = append(states, m.st.stateStyle(s, false).Render(stateIcon(s))+" "+m.st.muted.Render(s.String()))
	}

	lines := []string{loop, "", strings.Join(states, "   "), ""}

	render := func(g keyGroup, colW int) []string {
		out := []string{m.st.title.Render(g.Title)}
		for _, b := range g.Bindings {
			hp := b.Help()
			out = append(out, fitLine(m.st.key(padRight(hp.Key, 9))+" "+m.st.muted.Render(hp.Desc), colW))
		}
		return append(out, "")
	}
	groups := m.keys.guideGroups() // Move, Agents, Worktrees, Diff view, Canopy
	if w >= 70 {
		colW := (w - 3) / 2
		var left, right []string
		// Balanced by height: Move, Worktrees | Agents, Diff view, Canopy.
		for i, g := range groups {
			if i == 1 || i == 3 || i == 4 {
				right = append(right, render(g, colW)...)
			} else {
				left = append(left, render(g, colW)...)
			}
		}
		for i := 0; i < max(len(left), len(right)); i++ {
			l, r := "", ""
			if i < len(left) {
				l = left[i]
			}
			if i < len(right) {
				r = right[i]
			}
			lines = append(lines, fitLine(l, colW)+"   "+r)
		}
	} else {
		for _, g := range groups {
			lines = append(lines, render(g, w)...)
		}
	}
	for len(lines) > 0 && strings.TrimSpace(ansi.Strip(lines[len(lines)-1])) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// syncGuide sizes the guide viewport for the current terminal.
func (m *Model) syncGuide() {
	w := m.guideWidth()
	content := m.guideLines(w)
	// Card chrome: border 2, padding 2, a "↓ more" row 2; keep a row free above and below.
	h := max(3, min(len(content), m.height-8))
	offset := m.guideVP.YOffset
	m.guideVP = viewport.New(w, h)
	m.guideVP.SetContent(strings.Join(content, "\n"))
	m.guideVP.SetYOffset(offset)
}

func (m *Model) renderGuideCard() string {
	w := m.guideWidth()
	if m.guideVP.Width != w {
		m.syncGuide()
	}
	lines := strings.Split(m.guideVP.View(), "\n")
	if !m.guideVP.AtBottom() {
		lines = append(lines, "", m.st.warn.Render("↓ more"))
	}
	return m.card(lines, w)
}

// ── Command palette ──────────────────────────────────────────────────────────

func (m *Model) renderPaletteCard() string {
	w := m.cardWidth(60)
	items := m.filterCommands(m.paletteInput.Value(), m.paletteFrom == modeDiff)
	if m.paletteCursor >= len(items) {
		m.paletteCursor = max(0, len(items)-1)
	}
	m.paletteInput.Width = w - 3
	lines := []string{m.st.accent.Render("› ") + m.paletteInput.View(), ""}
	// visible rows; the window scrolls with the cursor.
	visible := max(3, min(10, m.height-12))
	start := 0
	if m.paletteCursor >= visible {
		start = m.paletteCursor - visible + 1
	}
	end := min(len(items), start+visible)
	for i := start; i < end; i++ {
		lines = append(lines, m.paletteRow(items[i], i == m.paletteCursor, w))
	}
	if len(items) == 0 {
		lines = append(lines, m.st.muted.Render("  no match"))
	}
	var status []string
	if start > 0 {
		status = append(status, m.st.muted.Render(fmt.Sprintf("↑ %d", start)))
	}
	if len(items) > end {
		status = append(status, m.st.muted.Render(fmt.Sprintf("↓ %d more", len(items)-end)))
	}
	if len(items) > 0 && !items[m.paletteCursor].ok {
		status = append([]string{m.st.warn.Render(items[m.paletteCursor].reason)}, status...)
	}
	if len(status) > 0 {
		lines = append(lines, "", strings.Join(status, "   "))
	}
	return m.card(lines, w)
}

func (m *Model) paletteRow(it paletteItem, sel bool, w int) string {
	bg := lipgloss.NewStyle()
	base, hl := m.st.fg, m.st.accent.Bold(true)
	if !it.ok {
		base = m.st.muted
	}
	rail := " "
	if sel {
		bg = m.st.selRow
		rail = m.st.selRail.Render("▌")
		base, hl = m.onRow(base, true), m.onRow(hl, true)
	}
	matched := map[int]bool{}
	for _, i := range it.matches {
		matched[i] = true
	}
	var title strings.Builder
	for i, r := range []rune(it.cmd.title) {
		if matched[i] {
			title.WriteString(hl.Render(string(r)))
		} else {
			title.WriteString(base.Render(string(r)))
		}
	}
	// Unavailable commands say so in words, not only in a dimmer colour.
	right := ""
	if !it.ok {
		right = m.onRow(m.st.muted, sel).Render("n/a")
	} else if len(it.cmd.key.Keys()) > 0 {
		right = m.onRow(m.st.muted, sel).Render(it.cmd.key.Help().Key)
	}
	line := rail + bg.Render(" ") + title.String()
	gap := w - ansi.StringWidth(line) - ansi.StringWidth(right) - 1
	return m.st.selLine(line+bg.Render(strings.Repeat(" ", max(1, gap)))+right+bg.Render(" "), sel)
}

// ── Theme picker ─────────────────────────────────────────────────────────────

func (m *Model) renderThemeCard() string {
	w := m.cardWidth(30)
	lines := []string{m.st.cardHead.Render("Theme"), ""}
	for i, t := range builtinThemes {
		sel := i == m.themeCursor
		sw := ""
		for _, c := range []lipgloss.Color{t.Accent, t.Info, t.Warn, t.Error} {
			sw += m.onRow(lipgloss.NewStyle().Foreground(c), sel).Render("●")
		}
		if sel {
			sw += m.st.selRow.Render("  ")
		} else {
			sw += "  "
		}
		lines = append(lines, m.pickRow(sw, t.Label, "", sel, w))
	}
	lines = append(lines, "", m.hints("⏎", "save", "esc", "cancel"))
	return m.card(lines, w)
}

// ── Input cards ──────────────────────────────────────────────────────────────

func (m *Model) inputLine(w int) string {
	m.input.Width = w - 3
	return m.st.accent.Render("› ") + m.input.View()
}

func (m *Model) renderInputCard() string {
	w := m.cardWidth(52)
	var lines []string
	switch m.mode {
	case modeNewWorktree:
		lines = []string{m.st.cardHead.Render("New worktree"), "", m.inputLine(w), "", m.hints("⏎", "next", "esc", "cancel")}
	case modeNewWorktreeBase:
		lines = []string{m.st.cardHead.Render(m.newBranch) + m.st.muted.Render("  from"), "", m.inputLine(w), "", m.hints("⏎", "create", "esc", "back")}
	case modeSendInput:
		e := m.selected()
		lines = []string{m.st.cardHead.Render("Reply to " + branchLabel(e.wt))}
		if ctx := lastLines(ansi.Strip(e.agent.Snapshot()), 5); len(ctx) > 0 {
			lines = append(lines, "")
			for _, l := range ctx {
				lines = append(lines, m.st.muted.Render(l))
			}
		}
		lines = append(lines, "", m.inputLine(w), "", m.hints("⏎", "send", "esc", "cancel"))
	}
	return m.card(lines, w)
}

// lastLines is the agent's last block of output (up to n lines, stopping at a
// blank line), which is the question it's waiting on.
func lastLines(s string, n int) []string {
	s, _ = cleanSnapshot(s)
	lines := strings.Split(s, "\n")
	var out []string
	for i := len(lines) - 1; i >= 0 && len(out) < n; i-- {
		l := strings.TrimRight(lines[i], " ")
		if strings.TrimSpace(l) == "" {
			if len(out) > 0 {
				break
			}
			continue
		}
		out = append([]string{l}, out...)
	}
	return out
}

func (m *Model) renderConfirmDeleteCard() string {
	w := m.cardWidth(44)
	e := m.selected()
	lines := []string{
		m.st.errorS.Render("Delete " + branchLabel(e.wt) + "?"),
		m.st.muted.Render("folder, branch and agent · 5s to undo"),
		"",
		m.st.keyAs("y", m.st.errorS) + " " + m.st.muted.Render("delete") + "   " + m.st.keyAs("n", m.st.title) + " " + m.st.muted.Render("keep"),
	}
	card := m.st.card.BorderForeground(m.theme.Error)
	return card.Render(fitBlock(strings.Join(lines, "\n"), w, len(lines)))
}

func (m *Model) renderAgentPickerCard() string {
	w := m.cardWidth(44)
	lines := []string{m.st.cardHead.Render("Run"), ""}
	for i, p := range m.pickerAgents {
		extra := ""
		if p.Command != p.Name {
			extra = p.Command
		}
		lines = append(lines, m.pickRow("", p.Name, extra, i == m.pickerCursor, w))
	}
	lines = append(lines, "", m.hints("⏎", "run", "esc", "cancel"))
	return m.card(lines, w)
}

// pickRow is one row of a picker, drawn like the worktree list: a ▌ rail and
// the selection background across the whole row.
func (m *Model) pickRow(prefix, label, extra string, sel bool, w int) string {
	bg, ls, ms, rail := lipgloss.NewStyle(), m.st.fg, m.st.muted, " "
	if sel {
		bg, ls, ms = m.st.selRow, m.st.selFg, m.onRow(m.st.muted, true)
		rail = m.st.selRail.Render("▌")
	}
	line := rail + bg.Render(" ") + prefix + ls.Render(label)
	if extra != "" {
		line += bg.Render("  ") + ms.Render(extra)
	}
	if n := ansi.StringWidth(line); n < w {
		line += bg.Render(strings.Repeat(" ", w-n))
	}
	return m.st.selLine(fitLine(line, w), sel)
}

// entryAtY maps a terminal row to the worktree drawn there, or -1.
// Rows: header, a blank row, then one line per worktree with a spacer after it.
func (m *Model) entryAtY(y int) int {
	row := y - listTop
	if row < 0 || row%2 == 1 {
		return -1
	}
	idx := m.worktreeScroll + row/2
	if idx >= len(m.entries) || (m.listPerPage > 0 && row/2 >= m.listPerPage) {
		return -1
	}
	return idx
}
