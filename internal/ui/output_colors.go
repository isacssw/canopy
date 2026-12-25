package ui

import (
	"image/color"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type semanticColor struct {
	name  string
	value ansi.RGBColor
}

// themeRemapper maps the colours in agent output to a theme.
type themeRemapper struct {
	theme  Theme
	seqs   sgrCache
	parser *ansi.Parser // writes to out
	out    strings.Builder
}

func newThemeRemapper(theme Theme) *themeRemapper {
	r := &themeRemapper{theme: theme, seqs: sgrCache{}, parser: ansi.NewParser()}
	out := &r.out
	r.parser.SetHandler(ansi.Handler{
		Print: func(r rune) {
			out.WriteRune(r)
		},
		Execute: func(b byte) {
			out.WriteByte(b)
		},
		HandleCsi: func(cmd ansi.Cmd, params ansi.Params) {
			if cmd.Final() == 'm' && cmd.Prefix() == 0 && cmd.Intermediate() == 0 {
				out.WriteString(remapSGR(params, theme))
				return
			}
			writeCSI(out, cmd, params)
		},
		HandleEsc: func(cmd ansi.Cmd) {
			writeESC(out, cmd)
		},
		HandleDcs: func(cmd ansi.Cmd, params ansi.Params, data []byte) {
			writeDCS(out, cmd, params, data)
		},
		HandleOsc: func(cmd int, data []byte) {
			out.WriteString("\x1b]")
			out.WriteString(strconv.Itoa(cmd))
			if len(data) > 0 {
				out.WriteByte(';')
				out.Write(data)
			}
			out.WriteString("\x1b\\")
		},
		HandlePm: func(data []byte) {
			writeStringSeq(out, "\x1b^", data)
		},
		HandleApc: func(data []byte) {
			writeStringSeq(out, "\x1b_", data)
		},
		HandleSos: func(data []byte) {
			writeStringSeq(out, "\x1bX", data)
		},
	})
	return r
}

// line maps one line of output. Text and SGR sequences are nearly all of it, so
// only a line with anything else goes through the ANSI parser.
func (r *themeRemapper) line(s string) string {
	var out strings.Builder
	out.Grow(len(s) * 2)
	for rest := s; ; {
		i := strings.IndexByte(rest, '\x1b')
		if i < 0 {
			out.WriteString(rest)
			return out.String()
		}
		n := sgrLen(rest[i:])
		if n == 0 {
			return r.parse(s)
		}
		out.WriteString(rest[:i])
		out.WriteString(r.seqs.get(rest[i:i+n], r.parse))
		rest = rest[i+n:]
	}
}

func (r *themeRemapper) parse(s string) string {
	r.out.Reset()
	r.parser.Reset()
	r.parser.Parse([]byte(s))
	return r.out.String()
}

func remapSGR(params ansi.Params, theme Theme) string {
	if len(params) == 0 {
		return "\x1b[0m"
	}

	parts := make([]string, 0, len(params))
	for i := 0; i < len(params); i++ {
		p := params[i].Param(0)
		switch {
		case p == 38 || p == 48 || p == 58:
			// ReadStyleColor takes the parameters from the 38 on and returns how
			// many it used, the 38 included.
			var c color.Color
			read := ansi.ReadStyleColor(params[i:], &c)
			if read <= 0 {
				parts = append(parts, strconv.Itoa(p))
				continue
			}
			i += read - 1
			switch {
			case p == 48:
				parts = append(parts, "49")
			case c != nil: // nil when the sequence names no colour (38;0)
				parts = append(parts, rgbSGRParams(p, nearestSemanticColor(c, theme))...)
			}
		case params[i].HasMore():
			// Keep sub-parameters together: 4:3 is a curly underline.
			sub := strconv.Itoa(p)
			for params[i].HasMore() && i+1 < len(params) {
				i++
				sub += ":" + strconv.Itoa(params[i].Param(0))
			}
			parts = append(parts, sub)
		case p == 39:
			parts = append(parts, rgbSGRParams(38, themeColorToRGB(theme.Fg))...)
		case p == 2:
			// Faint text is unreadable on light backgrounds; use the theme's muted colour.
			parts = append(parts, rgbSGRParams(38, themeColorToRGB(theme.Muted))...)
		case p == 49:
			parts = append(parts, "49")
		case p == 32 || p == 92:
			// Basic hues map to roles, so the accent stays Canopy's own.
			parts = append(parts, rgbSGRParams(38, themeColorToRGB(theme.Success))...)
		case p == 31 || p == 91:
			parts = append(parts, rgbSGRParams(38, themeColorToRGB(theme.Error))...)
		case p == 33 || p == 93:
			parts = append(parts, rgbSGRParams(38, themeColorToRGB(theme.Warn))...)
		case p == 34 || p == 94 || p == 36 || p == 96 || p == 35 || p == 95:
			// Blue, cyan and magenta are decorative; red would read as an error.
			parts = append(parts, rgbSGRParams(38, themeColorToRGB(theme.Info))...)
		case 30 <= p && p <= 37:
			parts = append(parts, rgbSGRParams(38, nearestSemanticColor(ansi.BasicColor(p-30), theme))...)
		case 90 <= p && p <= 97:
			parts = append(parts, rgbSGRParams(38, nearestSemanticColor(ansi.BasicColor(p-90+8), theme))...)
		case 40 <= p && p <= 47:
			parts = append(parts, "49")
		case 100 <= p && p <= 107:
			parts = append(parts, "49")
		default:
			parts = append(parts, strconv.Itoa(p))
		}
	}

	if len(parts) == 0 {
		return "" // an empty SGR would be a reset
	}
	return "\x1b[" + strings.Join(parts, ";") + "m"
}

func nearestSemanticColor(c color.Color, theme Theme) ansi.RGBColor {
	target := normalizeColor(c)
	if neutral, ok := neutralSemanticColor(target, theme); ok {
		return neutral
	}

	candidates := []semanticColor{
		{name: "text", value: themeColorToRGB(theme.Fg)},
		{name: "muted", value: themeColorToRGB(theme.Muted)},
		{name: "accent", value: themeColorToRGB(theme.Accent)},
		{name: "green", value: themeColorToRGB(theme.Success)},
		{name: "yellow", value: themeColorToRGB(theme.Warn)},
		{name: "red", value: themeColorToRGB(theme.Error)},
		{name: "blue", value: themeColorToRGB(theme.Info)},
	}

	best := candidates[0].value
	bestDist := colorDistance(target, best)
	for _, candidate := range candidates[1:] {
		if dist := colorDistance(target, candidate.value); dist < bestDist {
			bestDist = dist
			best = candidate.value
		}
	}
	return best
}

func neutralSemanticColor(c ansi.RGBColor, theme Theme) (ansi.RGBColor, bool) {
	maxCh := maxRGB(c.R, c.G, c.B)
	minCh := minRGB(c.R, c.G, c.B)
	if int(maxCh)-int(minCh) > 18 {
		return ansi.RGBColor{}, false
	}

	luma := int(c.R)*299 + int(c.G)*587 + int(c.B)*114
	luma /= 1000

	switch {
	case luma >= 200:
		return themeColorToRGB(theme.Fg), true
	case luma <= 90:
		return themeColorToRGB(theme.Fg), true
	default:
		return themeColorToRGB(theme.Muted), true
	}
}

func rgbSGRParams(prefix int, c ansi.RGBColor) []string {
	return []string{
		strconv.Itoa(prefix),
		"2",
		strconv.Itoa(int(c.R)),
		strconv.Itoa(int(c.G)),
		strconv.Itoa(int(c.B)),
	}
}

func themeColorToRGB(c lipgloss.Color) ansi.RGBColor {
	raw := strings.TrimPrefix(string(c), "#")
	if len(raw) != 6 {
		return ansi.RGBColor{}
	}

	value, err := strconv.ParseUint(raw, 16, 32)
	if err != nil {
		return ansi.RGBColor{}
	}

	return ansi.RGBColor{
		R: uint8(value >> 16),
		G: uint8((value >> 8) & 0xff),
		B: uint8(value & 0xff),
	}
}

func normalizeColor(c color.Color) ansi.RGBColor {
	r, g, b, _ := c.RGBA()
	return ansi.RGBColor{
		R: uint8(r >> 8),
		G: uint8(g >> 8),
		B: uint8(b >> 8),
	}
}

func colorDistance(a, b ansi.RGBColor) int64 {
	dr := int64(a.R) - int64(b.R)
	dg := int64(a.G) - int64(b.G)
	db := int64(a.B) - int64(b.B)
	return dr*dr + dg*dg + db*db
}

func maxRGB(a, b, c uint8) uint8 {
	if a < b {
		a = b
	}
	if a < c {
		a = c
	}
	return a
}

func minRGB(a, b, c uint8) uint8 {
	if a > b {
		a = b
	}
	if a > c {
		a = c
	}
	return a
}

func writeCSI(out *strings.Builder, cmd ansi.Cmd, params ansi.Params) {
	out.WriteString("\x1b[")
	if prefix := cmd.Prefix(); prefix != 0 {
		out.WriteByte(prefix)
	}
	out.WriteString(serializeParams(params))
	if intermediate := cmd.Intermediate(); intermediate != 0 {
		out.WriteByte(intermediate)
	}
	out.WriteByte(cmd.Final())
}

func writeESC(out *strings.Builder, cmd ansi.Cmd) {
	out.WriteByte('\x1b')
	if intermediate := cmd.Intermediate(); intermediate != 0 {
		out.WriteByte(intermediate)
	}
	out.WriteByte(cmd.Final())
}

func writeDCS(out *strings.Builder, cmd ansi.Cmd, params ansi.Params, data []byte) {
	out.WriteString("\x1bP")
	if prefix := cmd.Prefix(); prefix != 0 {
		out.WriteByte(prefix)
	}
	out.WriteString(serializeParams(params))
	if intermediate := cmd.Intermediate(); intermediate != 0 {
		out.WriteByte(intermediate)
	}
	out.WriteByte(cmd.Final())
	out.Write(data)
	out.WriteString("\x1b\\")
}

func writeStringSeq(out *strings.Builder, prefix string, data []byte) {
	out.WriteString(prefix)
	out.Write(data)
	out.WriteString("\x1b\\")
}

func serializeParams(params ansi.Params) string {
	var out strings.Builder
	first := true
	prevHasMore := false
	params.ForEach(0, func(_ int, param int, hasMore bool) {
		if !first {
			if prevHasMore {
				out.WriteByte(':')
			} else {
				out.WriteByte(';')
			}
		}
		out.WriteString(strconv.Itoa(param))
		first = false
		prevHasMore = hasMore
	})
	return out.String()
}
