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

func TestResolveOutputColorModePlainUnderNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	if got := resolveOutputColorMode(&config.Config{}, ThemeByName("")); got != outputColorModePlain {
		t.Fatalf("resolveOutputColorMode() = %q, want %q under NO_COLOR", got, outputColorModePlain)
	}
}

func TestRenderSnapshotPlainStripsANSI(t *testing.T) {
	m := newTestModel(100, 30)
	m.outputColors = outputColorModePlain

	got := m.renderSnapshot("\x1b[31merror\x1b[0m\nok")

	if strings.Contains(got, "\x1b[31m") {
		t.Fatalf("renderSnapshot() left ANSI escapes in plain mode: %q", got)
	}
	if !strings.Contains(got, "error\nok") {
		t.Fatalf("renderSnapshot() = %q, want stripped content", got)
	}
}

func TestRenderSnapshotPreserveKeepsANSI(t *testing.T) {
	m := newTestModel(100, 30)
	m.outputColors = outputColorModePreserve

	if got := m.renderSnapshot("\x1b[31merror\x1b[0m"); !strings.Contains(got, "\x1b[31m") {
		t.Fatalf("renderSnapshot() = %q, want ANSI-preserved output", got)
	}
}

func TestRenderSnapshotAdaptiveRemapsLightModeANSI(t *testing.T) {
	m := newTestModel(100, 30)
	m.applyTheme(ThemeByName("canopy-light"))
	m.outputColors = outputColorModeAdaptive

	got := m.renderSnapshot("\x1b[97mbright\x1b[41m alert\x1b[0m")

	if strings.Contains(got, "\x1b[97m") || strings.Contains(got, "\x1b[41m") {
		t.Fatalf("renderSnapshot() left unsafe ANSI colors in adaptive mode: %q", got)
	}
	// Bright white becomes the theme's primary text colour (#141c17).
	if !strings.Contains(got, "\x1b[38;2;20;28;23mbright") {
		t.Fatalf("renderSnapshot() = %q, want remapped foreground color", got)
	}
	if !strings.Contains(got, "\x1b[49m") {
		t.Fatalf("renderSnapshot() = %q, want default background reset", got)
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
		if got := m.renderSnapshot(in); !strings.Contains(got, want) {
			t.Errorf("renderSnapshot(%q) = %q, want %q", in, got, want)
		}
	}
}
