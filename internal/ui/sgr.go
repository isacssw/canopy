package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Helpers for the SGR (colour and style) sequences in a frame. Drawing runs on
// every agent update, so these skip the general ANSI parser where they can.

// sgrLen is the length of the SGR sequence s starts with, or 0.
func sgrLen(s string) int {
	if len(s) < 3 || s[0] != '\x1b' || s[1] != '[' {
		return 0
	}
	for i := 2; i < len(s); i++ {
		switch c := s[i]; {
		case c == 'm':
			return i + 1
		case (c < '0' || c > '9') && c != ';' && c != ':':
			return 0
		}
	}
	return 0
}

// cells is ansi.StringWidth, faster for ASCII text with SGR sequences.
func cells(s string) int {
	w, text := 0, 0 // text is the length of the ASCII run ending at i
	for i := 0; i < len(s); {
		if c := s[i]; c >= 0x20 && c < 0x7f {
			w++
			i++
			text++
		} else if n := sgrLen(s[i:]); n > 0 {
			i += n
			text = 0
		} else {
			if text > 0 { // the character before may combine with this one
				w--
				i--
			}
			return w + ansi.StringWidth(s[i:])
		}
	}
	return w
}

// sgrCache remembers what an SGR sequence is replaced with. Agents print the
// same few sequences over and over.
type sgrCache map[string]string

func (c sgrCache) get(seq string, replace func(string) string) string {
	out, ok := c[seq]
	if !ok {
		if len(c) >= 4096 { // a truecolor gradient; don't grow forever
			clear(c)
		}
		out = replace(seq)
		c[strings.Clone(seq)] = out // seq may be a slice of a whole snapshot
	}
	return out
}

// pen is the style left open at some point in agent output.
type pen struct {
	attrs         [10]bool // SGR 1–9, except underline
	underline     string   // "4", "4:3", "21"
	fg, bg, color string   // SGR parameters; color is the underline's
}

// write applies every SGR sequence in s.
func (p *pen) write(s string) {
	for {
		i := strings.IndexByte(s, '\x1b')
		if i < 0 {
			return
		}
		s = s[i:]
		n := sgrLen(s)
		if n == 0 {
			s = s[1:]
			continue
		}
		p.apply(s[2 : n-1])
		s = s[n:]
	}
}

func (p *pen) apply(params string) {
	for more := true; more; {
		var v string
		rest := params
		v, params, more = strings.Cut(params, ";")
		switch v {
		case "", "0":
			*p = pen{}
		case "1", "2", "3", "5", "6", "7", "8", "9":
			p.attrs[v[0]-'0'] = true
		case "4", "21":
			p.underline = v
		case "22":
			p.attrs[1], p.attrs[2] = false, false
		case "24":
			p.underline = ""
		case "25":
			p.attrs[5], p.attrs[6] = false, false
		case "23", "27", "28", "29":
			p.attrs[v[1]-'0'] = false
		case "39":
			p.fg = ""
		case "49":
			p.bg = ""
		case "59":
			p.color = ""
		case "38", "48", "58": // 38;5;n or 38;2;r;g;b
			args := 0
			if strings.HasPrefix(params, "5;") {
				args = 2
			} else if strings.HasPrefix(params, "2;") {
				args = 4
			} else {
				continue // malformed: no colour to keep
			}
			for ; args > 0 && more; args-- {
				_, params, more = strings.Cut(params, ";")
			}
			p.setColor(v, strings.TrimSuffix(rest[:len(rest)-len(params)], ";"))
		default:
			switch {
			case strings.HasPrefix(v, "4:"):
				p.underline = v
			case strings.Contains(v, ":"): // 38:5:n or 38:2::r:g:b
				kind, _, _ := strings.Cut(v, ":")
				p.setColor(kind, v)
			case len(v) == 2 && (v[0] == '3' || v[0] == '9'):
				p.fg = v
			case len(v) == 2 && v[0] == '4' || len(v) == 3 && v[:2] == "10":
				p.bg = v
			}
		}
	}
}

func (p *pen) setColor(kind, params string) {
	switch kind {
	case "38":
		p.fg = params
	case "48":
		p.bg = params
	case "58":
		p.color = params
	}
}

// sequence sets the pen's style on default text, or is "" for a clear pen.
func (p *pen) sequence() string {
	if *p == (pen{}) {
		return ""
	}
	var parts []string
	for i, on := range p.attrs {
		if on {
			parts = append(parts, string(rune('0'+i)))
		}
	}
	for _, s := range []string{p.underline, p.fg, p.bg, p.color} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return "\x1b[" + strings.Join(parts, ";") + "m"
}

// painter fills the theme's background and default text colour behind a whole
// frame, so a theme looks the same on any terminal background (a light theme on
// a dark terminal stays readable). Every reset in the frame re-applies them. It
// does nothing when colour is off.
type painter struct {
	bg, fg string
	seqs   sgrCache
}

func newPainter(t Theme) *painter {
	return &painter{
		bg:   sgrPrefix(lipgloss.NewStyle().Background(t.Bg)),
		fg:   sgrPrefix(lipgloss.NewStyle().Foreground(t.Fg)),
		seqs: sgrCache{},
	}
}

func (p *painter) paint(frame string) string {
	if p.bg == "" {
		return frame
	}
	restore := func(seq string) string { return seq + restoreAfter(seq, p.bg, p.fg) }
	var out strings.Builder
	out.Grow(len(frame) * 3 / 2)
	for more := true; more; {
		var line string
		line, frame, more = strings.Cut(frame, "\n")
		out.WriteString(p.bg)
		out.WriteString(p.fg)
		for {
			i := strings.IndexByte(line, '\x1b')
			if i < 0 {
				break
			}
			out.WriteString(line[:i])
			line = line[i:]
			n := sgrLen(line)
			if n > 0 {
				out.WriteString(p.seqs.get(line[:n], restore))
			} else {
				n = 1
				out.WriteByte('\x1b')
			}
			line = line[n:]
		}
		out.WriteString(line)
		out.WriteString("\x1b[0m")
		if more {
			out.WriteByte('\n')
		}
	}
	return out.String()
}
