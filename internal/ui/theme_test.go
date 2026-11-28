package ui

import (
	"math"
	"strconv"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func luminance(hex lipgloss.Color) float64 {
	s := string(hex)[1:]
	ch := func(i int) float64 {
		v, _ := strconv.ParseUint(s[i:i+2], 16, 8)
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*ch(0) + 0.7152*ch(2) + 0.0722*ch(4)
}

func contrast(a, b lipgloss.Color) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Every text colour must be readable (WCAG AA, 4.5:1) on the background and on
// the selected row, in every theme.
func TestThemesMeetContrastAA(t *testing.T) {
	for _, th := range builtinThemes {
		text := map[string]lipgloss.Color{
			"fg": th.Fg, "muted": th.Muted, "accent": th.Accent,
			"success": th.Success, "info": th.Info, "warn": th.Warn, "error": th.Error,
		}
		for _, bgName := range []string{"bg", "selected"} {
			bg := th.Bg
			if bgName == "selected" {
				bg = th.SelBg
			}
			for name, c := range text {
				if r := contrast(c, bg); r < 4.5 {
					t.Errorf("%s: %s %s on %s %s = %.2f:1, want ≥ 4.5:1", th.Name, name, c, bgName, bg, r)
				}
			}
		}
		// Borders are UI components: 1.4:1 keeps them visible without competing with text.
		if r := contrast(th.Border, th.Bg); r < 1.4 {
			t.Errorf("%s: border on bg = %.2f:1, too faint", th.Name, r)
		}
	}
}

func TestThemeDarkFlagMatchesBackground(t *testing.T) {
	for _, th := range builtinThemes {
		if dark := luminance(th.Bg) < 0.2; dark != th.Dark {
			t.Errorf("%s: Dark = %v but background luminance says %v", th.Name, th.Dark, dark)
		}
	}
}

func TestLookupThemeAcceptsAliasesAndCase(t *testing.T) {
	cases := map[string]string{
		"": "canopy", "github-dark": "canopy", "light": "canopy-light",
		"Tokyo-Night": "tokyo-night", " gruvbox ": "gruvbox", "catppuccin": "catppuccin",
	}
	for in, want := range cases {
		got, ok := LookupTheme(in)
		if !ok || got.Name != want {
			t.Errorf("LookupTheme(%q) = %q, %v; want %q, true", in, got.Name, ok, want)
		}
	}
	if got, ok := LookupTheme("no-such-theme"); ok || got.Name != DefaultThemeName {
		t.Errorf("LookupTheme(unknown) = %q, %v; want default, false", got.Name, ok)
	}
}

func TestNextThemeNameWraps(t *testing.T) {
	names := ThemeNames()
	if got := nextThemeName(names[len(names)-1], 1); got != names[0] {
		t.Fatalf("nextThemeName(last) = %q, want %q", got, names[0])
	}
	if got := nextThemeName(names[0], -1); got != names[len(names)-1] {
		t.Fatalf("nextThemeName(first, -1) = %q, want %q", got, names[len(names)-1])
	}
}

func TestSwitchingThemeAtRuntimeSavesIt(t *testing.T) {
	var saved string
	orig := saveTheme
	saveTheme = func(name string) error { saved = name; return nil }
	defer func() { saveTheme = orig }()

	m := newTestModel(100, 30)
	cmd := m.setTheme("tokyo-night", true)
	if m.theme.Name != "tokyo-night" {
		t.Fatalf("theme = %q, want tokyo-night", m.theme.Name)
	}
	msg := cmd()
	if saved != "tokyo-night" {
		t.Fatalf("saved theme = %q, want tokyo-night", saved)
	}
	if tm, ok := msg.(toastMsg); !ok || tm.kind != toastSuccess {
		t.Fatalf("setTheme message = %#v, want a success toast", msg)
	}
}

func TestThemePickerEscRevertsPreview(t *testing.T) {
	m := newTestModel(100, 30)
	m.openThemePicker()
	m.handleKey(keyMsg("j"))
	if m.theme.Name == "canopy" {
		t.Fatal("moving in the picker should preview the next theme")
	}
	m.handleKey(keyMsg("esc"))
	if m.theme.Name != "canopy" || m.mode != modeNormal {
		t.Fatalf("after esc theme = %q mode = %v, want canopy and normal", m.theme.Name, m.mode)
	}
}
