package ui

import (
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Theme is a palette of semantic tokens. Views ask for a role (muted text, a
// warning, the focused border), never for a hue, so every theme can tune its
// own values and a new theme is one table entry.
//
// Colours are hex strings; Lip Gloss maps them to the nearest 256- or 16-colour
// value on terminals without true colour and drops them under NO_COLOR.
type Theme struct {
	Name  string
	Label string // human name shown in pickers
	Dark  bool

	Bg      lipgloss.Color // the terminal background the palette is designed for
	Surface lipgloss.Color // footer, key caps, cards
	SelBg   lipgloss.Color // selected row
	Border  lipgloss.Color // inactive panel borders
	Subtle  lipgloss.Color // separators, dimmed backdrop text (decorative only)
	Muted   lipgloss.Color // secondary text
	Fg      lipgloss.Color // primary text
	Accent  lipgloss.Color // brand, titles, the focused border
	Success lipgloss.Color // done, additions
	Info    lipgloss.Color // running
	Warn    lipgloss.Color // waiting, attention
	Error   lipgloss.Color // error, deletions
}

// DefaultThemeName is used when the config names no theme or an unknown one.
const DefaultThemeName = "canopy"

var builtinThemes = []Theme{
	{
		Name: "canopy", Label: "Canopy", Dark: true,
		Bg: "#0e1310", Surface: "#18211c", SelBg: "#1f2d25", Border: "#2e3d35", Subtle: "#4f6157",
		Muted: "#9aaca1", Fg: "#e3ece6", Accent: "#6fcf97",
		Success: "#a6d46a", Info: "#6cb8e6", Warn: "#e8b866", Error: "#f2777a",
	},
	{
		Name: "canopy-light", Label: "Canopy Light", Dark: false,
		Bg: "#fbfcfa", Surface: "#edf2ee", SelBg: "#dcebe1", Border: "#c3d0c8", Subtle: "#a3b1a8",
		Muted: "#4c5a52", Fg: "#141c17", Accent: "#1b6e43",
		Success: "#3d6b0e", Info: "#1a62a0", Warn: "#7f5300", Error: "#b3261e",
	},
	{
		Name: "catppuccin", Label: "Catppuccin Mocha", Dark: true,
		Bg: "#1e1e2e", Surface: "#181825", SelBg: "#313244", Border: "#45475a", Subtle: "#6c7086",
		Muted: "#a6adc8", Fg: "#cdd6f4", Accent: "#cba6f7",
		Success: "#a6e3a1", Info: "#89b4fa", Warn: "#f9e2af", Error: "#f38ba8",
	},
	{
		Name: "tokyo-night", Label: "Tokyo Night", Dark: true,
		Bg: "#1a1b26", Surface: "#16161e", SelBg: "#283457", Border: "#3b4261", Subtle: "#565f89",
		Muted: "#a9b1d6", Fg: "#c0caf5", Accent: "#7aa2f7",
		Success: "#9ece6a", Info: "#7dcfff", Warn: "#e0af68", Error: "#f7768e",
	},
	{
		Name: "gruvbox", Label: "Gruvbox Dark", Dark: true,
		Bg: "#282828", Surface: "#1d2021", SelBg: "#32302f", Border: "#504945", Subtle: "#7c6f64",
		Muted: "#bdae93", Fg: "#ebdbb2", Accent: "#8ec07c",
		Success: "#b8bb26", Info: "#83a598", Warn: "#fabd2f", Error: "#ff6655",
	},
	{
		Name: "nord", Label: "Nord", Dark: true,
		Bg: "#2e3440", Surface: "#3b4252", SelBg: "#3b4252", Border: "#4c566a", Subtle: "#616e88",
		Muted: "#c0c8d6", Fg: "#eceff4", Accent: "#88c0d0",
		Success: "#a3be8c", Info: "#8fbcbb", Warn: "#ebcb8b", Error: "#f0a0a6",
	},
}

// themeAliases keeps theme names from older configs working.
var themeAliases = map[string]string{
	"":                 DefaultThemeName,
	"github-dark":      "canopy",
	"dark":             "canopy",
	"light":            "canopy-light",
	"catppuccin-mocha": "catppuccin",
	"tokyonight":       "tokyo-night",
	"gruvbox-dark":     "gruvbox",
}

// ThemeNames lists the built-in themes in picker order.
func ThemeNames() []string {
	names := make([]string, len(builtinThemes))
	for i, t := range builtinThemes {
		names[i] = t.Name
	}
	return names
}

// LookupTheme resolves a config value (a theme name or an alias, any case) to a
// theme. ok is false for unknown names, which get the default.
func LookupTheme(name string) (Theme, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	if alias, found := themeAliases[key]; found {
		key = alias
	}
	for _, t := range builtinThemes {
		if t.Name == key {
			return t, true
		}
	}
	return builtinThemes[0], false
}

// ThemeByName returns the named theme, falling back to the default.
func ThemeByName(name string) Theme {
	t, _ := LookupTheme(name)
	return t
}

// nextThemeName returns the theme after current in picker order, wrapping.
func nextThemeName(current string, step int) string {
	names := ThemeNames()
	cur := ThemeByName(current).Name
	for idx, n := range names {
		if n == cur {
			return names[((idx+step)%len(names)+len(names))%len(names)]
		}
	}
	return names[0]
}

// ThemeAliasNames lists accepted legacy names, sorted, for docs and errors.
func ThemeAliasNames() []string {
	var out []string
	for k := range themeAliases {
		if k != "" {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
