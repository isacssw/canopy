package ui

import (
	"strings"
	"testing"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/config"
	"github.com/isacssw/canopy/internal/worktree"
)

func TestResolveOutputColorModeDefaultsToAdaptiveForLightTheme(t *testing.T) {
	if got := resolveOutputColorMode(&config.Config{}, ThemeByName("canopy-light")); got != outputColorModeAdaptive {
		t.Fatalf("resolveOutputColorMode() = %q, want %q", got, outputColorModeAdaptive)
	}
}

func TestResolveOutputColorModeHonorsExplicitConfig(t *testing.T) {
	if got := resolveOutputColorMode(&config.Config{OutputColors: "preserve"}, ThemeByName("light")); got != outputColorModePreserve {
		t.Fatalf("resolveOutputColorMode() = %q, want %q", got, outputColorModePreserve)
	}
}

func TestOutputColorsSettingIsApplied(t *testing.T) {
	const red = "\x1b[31merror\x1b[0m"
	want := map[string]string{
		"plain":    "error",
		"preserve": red + "\x1b[0m",
		"adaptive": "\x1b[38;2;242;119;122merror\x1b[0m\x1b[0m",
		"":         "\x1b[38;2;242;119;122merror\x1b[0m\x1b[0m",
	}
	for setting, want := range want {
		m := New(&config.Config{RepoRoot: "/tmp/project", OutputColors: setting})
		if got := rendered(m, red); got != want {
			t.Errorf("output_colors %q draws %q, want %q", setting, got, want)
		}
	}
}

func TestResolveOutputColorModePlainUnderNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if got := resolveOutputColorMode(&config.Config{}, ThemeByName("")); got != outputColorModePlain {
		t.Fatalf("resolveOutputColorMode() = %q, want %q under NO_COLOR", got, outputColorModePlain)
	}
}

// rendered is how m draws agent output that fits the pane.
func rendered(m *Model, output string) string {
	lines := strings.Split(output, "\n")
	return strings.Join(m.renderOutput(lines, 0, len(lines), 100), "\n")
}

func TestOutputPlainStripsANSI(t *testing.T) {
	m := newTestModel(100, 30)
	m.outputColors = outputColorModePlain

	got := rendered(m, "\x1b[31merror\x1b[0m\nok")

	if strings.Contains(got, "\x1b[31m") {
		t.Fatalf("output left ANSI escapes in plain mode: %q", got)
	}
	if !strings.Contains(got, "error\nok") {
		t.Fatalf("output = %q, want stripped content", got)
	}
}

func TestOutputPreserveKeepsANSI(t *testing.T) {
	m := newTestModel(100, 30)
	m.outputColors = outputColorModePreserve

	if got := rendered(m, "\x1b[31merror\x1b[0m"); !strings.Contains(got, "\x1b[31m") {
		t.Fatalf("output = %q, want ANSI-preserved output", got)
	}
}

func TestOutputAdaptiveRemapsLightModeANSI(t *testing.T) {
	m := newTestModel(100, 30)
	m.applyTheme(ThemeByName("canopy-light"))
	m.outputColors = outputColorModeAdaptive

	got := rendered(m, "\x1b[97mbright\x1b[41m alert\x1b[0m")

	if strings.Contains(got, "\x1b[97m") || strings.Contains(got, "\x1b[41m") {
		t.Fatalf("output left unsafe ANSI colors in adaptive mode: %q", got)
	}
	// Bright white becomes the theme's primary text colour (#141c17).
	if !strings.Contains(got, "\x1b[38;2;20;28;23mbright") {
		t.Fatalf("output = %q, want remapped foreground color", got)
	}
	if !strings.Contains(got, "\x1b[49m") {
		t.Fatalf("output = %q, want default background reset", got)
	}
}

func TestSelectedRowShowsRailAndKeepsState(t *testing.T) {
	m := newTestModel(100, 20,
		entry{wt: worktree.Worktree{Branch: "feat/example", Path: "/tmp/feat-example", BaseBranch: "main"}, agent: agent.NewWithState(agent.StatusError, "")},
	)
	view := m.View()
	if !strings.Contains(view, "▌") {
		t.Fatalf("selected row has no focus rail:\n%s", view)
	}
	if !strings.Contains(view, "▌ ✗ feat/example") {
		t.Fatalf("selected error row should keep its symbol:\n%s", view)
	}
}

func TestAdaptiveMapsBasicHuesToRoles(t *testing.T) {
	m := newTestModel(100, 30)
	m.outputColors = outputColorModeAdaptive
	cases := map[string]string{
		"\x1b[35mx": "\x1b[38;2;108;184;230m", // magenta → info, not error red
		"\x1b[32mx": "\x1b[38;2;166;212;106m", // green → success, not the accent
	}
	for in, want := range cases {
		if got := rendered(m, in); !strings.Contains(got, want) {
			t.Errorf("output of %q = %q, want %q", in, got, want)
		}
	}
}
