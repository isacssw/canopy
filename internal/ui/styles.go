package ui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/isacssw/canopy/internal/agent"
)

// noColorRequested reports whether the user asked for no colour
// (https://no-color.org). Lip Gloss already drops colours then; Canopy also
// switches focus and selection cues to reverse video and glyphs so nothing
// relies on colour alone.
var noColorRequested = func() bool {
	return os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb"
}

// styles holds every Lip Gloss style the views use, built from theme tokens.
type styles struct {
	plain bool // NO_COLOR: use attributes instead of colour for emphasis

	fg, muted, subtle, accent lipgloss.Style
	title                     lipgloss.Style // panel titles
	brand                     lipgloss.Style // "canopy" in the header

	border      lipgloss.Color
	borderFocus lipgloss.Color

	selRow   lipgloss.Style // selected row background
	selRail  lipgloss.Style // ▌ marker left of the selected row
	selFg    lipgloss.Style
	selMuted lipgloss.Style

	keyCap   lipgloss.Style // key in the footer and guide
	keyDesc  lipgloss.Style
	footer   lipgloss.Style
	card     lipgloss.Style // overlays
	cardHead lipgloss.Style

	success, info, warn, errorS lipgloss.Style
}

func newStyles(t Theme) styles {
	plain := noColorRequested()
	s := styles{
		plain:       plain,
		fg:          lipgloss.NewStyle().Foreground(t.Fg),
		muted:       lipgloss.NewStyle().Foreground(t.Muted),
		subtle:      lipgloss.NewStyle().Foreground(t.Subtle),
		accent:      lipgloss.NewStyle().Foreground(t.Accent),
		title:       lipgloss.NewStyle().Foreground(t.Fg).Bold(true),
		brand:       lipgloss.NewStyle().Foreground(t.Accent).Bold(true),
		border:      t.Border,
		borderFocus: t.Accent,
		selRow:      lipgloss.NewStyle().Background(t.SelBg),
		selRail:     lipgloss.NewStyle().Foreground(t.Accent).Background(t.SelBg).Bold(true),
		selFg:       lipgloss.NewStyle().Foreground(t.Fg).Background(t.SelBg).Bold(true),
		selMuted:    lipgloss.NewStyle().Foreground(t.Muted).Background(t.SelBg),
		keyCap:      lipgloss.NewStyle().Foreground(t.Fg).Bold(true),
		keyDesc:     lipgloss.NewStyle().Foreground(t.Muted),
		footer:      lipgloss.NewStyle().Foreground(t.Muted),
		card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(t.Accent).
			Padding(1, 2),
		cardHead: lipgloss.NewStyle().Foreground(t.Accent).Bold(true),
		success:  lipgloss.NewStyle().Foreground(t.Success),
		info:     lipgloss.NewStyle().Foreground(t.Info),
		warn:     lipgloss.NewStyle().Foreground(t.Warn).Bold(true),
		errorS:   lipgloss.NewStyle().Foreground(t.Error).Bold(true),
	}
	if plain {
		s.selRow = lipgloss.NewStyle().Reverse(true)
		s.selRail = lipgloss.NewStyle().Reverse(true).Bold(true)
		s.selFg = lipgloss.NewStyle().Reverse(true).Bold(true)
		s.selMuted = lipgloss.NewStyle().Reverse(true)
		s.card = s.card.Border(lipgloss.DoubleBorder())
		s.cardHead = s.cardHead.Underline(true)
	}
	return s
}

// key renders a key cap. Without colour it's bold (an attribute, not a
// colour), so keys stay distinct from their descriptions.
func (s styles) key(k string) string {
	if s.plain {
		return "\x1b[1m" + k + "\x1b[22m"
	}
	return s.keyCap.Render(k)
}

// keyAs renders a key cap in a specific style (bold without colour).
func (s styles) keyAs(k string, st lipgloss.Style) string {
	if s.plain {
		return "\x1b[1m" + k + "\x1b[22m"
	}
	return st.Bold(true).Render(k)
}

// selLine marks a selected line with reverse video under NO_COLOR, where Lip
// Gloss emits no styling at all. SGR 7 is an attribute, not a colour, so it's
// allowed by https://no-color.org. Colour themes use the row background instead.
func (s styles) selLine(line string, selected bool) string {
	if !selected || !s.plain {
		return line
	}
	return "\x1b[7m" + ansi.Strip(line) + "\x1b[0m"
}

// stateStyle colours an agent state. selected keeps the state colour on the
// selection background so the selected row never loses its signal.
func (s styles) stateStyle(st agent.Status, selected bool) lipgloss.Style {
	var out lipgloss.Style
	switch st {
	case agent.StatusRunning:
		out = s.info
	case agent.StatusWaiting:
		out = s.warn
	case agent.StatusDone:
		out = s.success
	case agent.StatusError:
		out = s.errorS
	default:
		out = s.muted
	}
	if selected {
		if s.plain {
			return out.Reverse(true)
		}
		out = out.Background(s.selRow.GetBackground())
	}
	return out
}

// stateIcon is the glyph for a state. Each state also always shows its word,
// so the signal never depends on colour or on telling glyphs apart.
func stateIcon(st agent.Status) string {
	switch st {
	case agent.StatusRunning:
		return "●"
	case agent.StatusWaiting:
		return "▲"
	case agent.StatusDone:
		return "✓"
	case agent.StatusError:
		return "✗"
	default:
		return "○"
	}
}
