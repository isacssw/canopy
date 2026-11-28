package ui

import (
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Minimum terminal size Canopy draws its UI in.
const (
	minWidth  = 44
	minHeight = 10
	// Below this width one pane shows at a time; tab switches list/output.
	singlePaneWidth = 60
)

// layout is the dashboard geometry for the current terminal size. Every view
// derives sizes from it, so the frame is always exactly width×height.
//
//	header           (1 row)
//	list │ output    (bodyH rows; a one-column divider between the panes)
//	footer           (1 row)
type layout struct {
	tooSmall       bool
	single         bool // one pane at a time
	bodyH          int
	listW          int
	outputW        int
	outputContentW int // output pane minus its 1-cell side padding
	outputBodyH    int // output pane minus its title row and the gap under it
}

func (m *Model) layout() layout {
	l := layout{}
	if m.width < minWidth || m.height < minHeight {
		l.tooSmall = true
		return l
	}
	l.bodyH = m.height - 3            // header, footer and the blank row above the footer
	l.outputBodyH = max(1, l.bodyH-1) // a blank row on top, no title side by side
	if m.width < singlePaneWidth {
		l.outputBodyH = max(1, l.bodyH-3) // blank, title, blank
		l.single = true
		l.listW = m.width
		l.outputW = m.width
		l.outputContentW = m.width - 4 // 2 cells each side, like the header
		return l
	}
	// Wide enough for the longest branch name (so nothing that fits gets cut),
	// between 24 and 36 cells.
	longest := 0
	for _, e := range m.entries {
		longest = max(longest, ansi.StringWidth(branchLabel(e.wt)))
	}
	w := min(max(longest+9, 24), 36) // room for a delete countdown too
	if m.cfg != nil && m.cfg.LeftPanelWidth >= 20 {
		w = m.cfg.LeftPanelWidth
	}
	w = min(w, m.width-30)
	l.listW = w
	l.outputW = m.width - w - 1
	l.outputContentW = l.outputW - 3 // 2 cells left of the text, 1 right
	return l
}

type diffGeometry struct {
	patchContentW, patchBodyH, fileRows int
}

// maxDiffFileRows is how many files the diff lists above the patch before
// collapsing the rest into "… N more".
const maxDiffFileRows = 3

// diffLayout is the geometry of the diff inside the output pane: a short
// file list, a blank row, then the patch.
func (m *Model) diffLayout() diffGeometry {
	l := m.layout()
	g := diffGeometry{patchContentW: max(1, l.outputContentW)}
	g.fileRows = min(len(m.diffFiles), maxDiffFileRows)
	if len(m.diffFiles) > maxDiffFileRows {
		g.fileRows++
	}
	g.patchBodyH = max(1, l.outputBodyH-g.fileRows-1)
	return g
}

// pane lays lines out in a w×h block with no border: a blank row, an optional
// title row (left and right parts; the caller includes the title's indent) and
// a blank row under it, then the body inset by pad.
func (m *Model) pane(title, right string, body []string, w, h, pad int) string {
	blank := strings.Repeat(" ", w)
	out := make([]string, 0, h)
	out = append(out, blank)
	if title != "" || right != "" {
		gap := w - ansi.StringWidth(title) - ansi.StringWidth(right) - 2
		if gap < 1 {
			right = ""
			gap = 1
		}
		out = append(out, fitLine(title+strings.Repeat(" ", gap)+right, w), blank)
	}
	padS := strings.Repeat(" ", pad)
	for _, l := range body {
		if len(out) >= h {
			break
		}
		out = append(out, fitLine(padS+l, w))
	}
	for len(out) < h {
		out = append(out, strings.Repeat(" ", w))
	}
	return strings.Join(out, "\n")
}

// divider is the one-column rule between panes, starting under the blank row.
func (m *Model) divider(h int) string {
	d := m.st.subtle.Render("│")
	rows := make([]string, h)
	for i := range rows {
		rows[i] = d
	}
	if h > 0 {
		rows[0] = " "
	}
	return strings.Join(rows, "\n")
}

// fitLine truncates s to exactly w cells (with … when cut) and pads it with
// spaces, closing any open style so nothing bleeds past the edge.
func fitLine(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if ansi.StringWidth(s) > w {
		s = ansi.Truncate(s, w, "…")
	}
	if strings.Contains(s, "\x1b") {
		s += "\x1b[0m"
	}
	if n := ansi.StringWidth(s); n < w {
		s += strings.Repeat(" ", w-n)
	}
	return s
}

// fitBlock makes s exactly w×h: lines fitted, missing lines blank, extra lines dropped.
func fitBlock(s string, w, h int) string {
	lines := strings.Split(s, "\n")
	out := make([]string, h)
	for i := 0; i < h; i++ {
		l := ""
		if i < len(lines) {
			l = lines[i]
		}
		out[i] = fitLine(l, w)
	}
	return strings.Join(out, "\n")
}

// truncateLines cuts every line of s to w cells so viewports never wrap.
func truncateLines(s string, w int) string {
	if w <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if ansi.StringWidth(l) > w {
			lines[i] = ansi.Truncate(l, w, "…") + "\x1b[0m"
		}
	}
	return strings.Join(lines, "\n")
}

// dim renders a view as a faded backdrop for an overlay.
func (m *Model) dim(view string) string {
	lines := strings.Split(view, "\n")
	for i, l := range lines {
		if m.st.plain {
			lines[i] = "\x1b[2m" + ansi.Strip(l) + "\x1b[22m"
		} else {
			lines[i] = m.st.subtle.Render(ansi.Strip(l))
		}
	}
	return strings.Join(lines, "\n")
}

// overlay draws card over base with its top-left corner at (left, top).
// base must be a full frame (every line the same width).
func overlay(base, card string, left, top int) string {
	baseLines := strings.Split(base, "\n")
	cardLines := strings.Split(card, "\n")
	cardW := 0
	for _, l := range cardLines {
		cardW = max(cardW, ansi.StringWidth(l))
	}
	for i, cl := range cardLines {
		row := top + i
		if row < 0 || row >= len(baseLines) {
			continue
		}
		bl := baseLines[row]
		leftPart := ansi.Truncate(bl, left, "")
		if n := ansi.StringWidth(leftPart); n < left {
			leftPart += strings.Repeat(" ", left-n)
		}
		rightPart := ansi.TruncateLeft(bl, left+cardW, "")
		baseLines[row] = leftPart + "\x1b[0m" + fitLine(cl, cardW) + rightPart
	}
	return strings.Join(baseLines, "\n")
}

// centerOverlay places card in the middle of base (w×h); upper puts it in the top third.
func centerOverlay(base, card string, w, h int, upper bool) string {
	cw, ch := lipgloss.Width(card), lipgloss.Height(card)
	left := max(0, (w-cw)/2)
	top := max(0, (h-ch)/2)
	if upper {
		top = max(1, h/6)
		if top+ch > h {
			top = max(0, h-ch)
		}
	}
	return overlay(base, card, left, top)
}

// paintTheme fills the theme's background and default text colour behind the
// whole frame, so a theme looks the same on any terminal background (a light
// theme on a dark terminal stays readable). Every reset in the frame
// re-applies them. It does nothing when colour is off.
func paintTheme(frame string, t Theme) string {
	bg := sgrPrefix(lipgloss.NewStyle().Background(t.Bg))
	fg := sgrPrefix(lipgloss.NewStyle().Foreground(t.Fg))
	if bg == "" {
		return frame
	}
	lines := strings.Split(frame, "\n")
	for i, l := range lines {
		lines[i] = bg + fg + sgrRe.ReplaceAllStringFunc(l, func(seq string) string {
			return seq + restoreAfter(seq, bg, fg)
		}) + "\x1b[0m"
	}
	return strings.Join(lines, "\n")
}

var sgrRe = regexp.MustCompile(`\x1b\[[0-9;:]*m`)

// restoreAfter returns what to re-apply after an SGR sequence so the theme's
// colours come back: both after a full reset, the background after 49 and the
// text colour after 39. Extended colour arguments (38;5;0, 48;2;r;g;b) are
// skipped so a colour index of 0 isn't mistaken for a reset.
func restoreAfter(seq, bg, fg string) string {
	body := strings.TrimSuffix(strings.TrimPrefix(seq, "\x1b["), "m")
	if body == "" {
		return bg + fg
	}
	params := strings.Split(strings.ReplaceAll(body, ":", ";"), ";")
	for i, p := range params {
		if p == "" {
			params[i] = "0" // an empty parameter is an implicit reset
		}
	}
	// Walk the parameters in order: a reset (0, 39, 49) asks for the theme's
	// colour back, and a colour set later in the same sequence cancels that.
	resetBg, resetFg := false, false
	for i := 0; i < len(params); i++ {
		p := params[i]
		switch {
		case p == "38" || p == "48" || p == "58":
			switch p {
			case "38":
				resetFg = false
			case "48":
				resetBg = false
			}
			if i+1 < len(params) && params[i+1] == "5" {
				i += 2
			} else if i+1 < len(params) && params[i+1] == "2" {
				i += 4
			}
		case p == "0" || p == "00":
			resetBg, resetFg = true, true
		case p == "49":
			resetBg = true
		case p == "39":
			resetFg = true
		case len(p) == 2 && (p[0] == '3' || p[0] == '9') && p[1] >= '0' && p[1] <= '7':
			resetFg = false
		case (len(p) == 2 && p[0] == '4' && p[1] >= '0' && p[1] <= '7') || (len(p) == 3 && p[:2] == "10" && p[2] >= '0' && p[2] <= '7'):
			resetBg = false
		}
	}
	out := ""
	if resetBg {
		out += bg
	}
	if resetFg {
		out += fg
	}
	return out
}

// sgrPrefix is the escape sequence a style emits before its text, or "".
func sgrPrefix(s lipgloss.Style) string {
	out := s.Render("x")
	if i := strings.Index(out, "x"); i > 0 {
		return out[:i]
	}
	return ""
}
