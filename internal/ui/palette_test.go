package ui

import (
	"strings"
	"testing"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/worktree"
)

func TestFuzzyMatchRanksWordStarts(t *testing.T) {
	a, _, okA := fuzzyMatch("rw", "Refresh worktrees")
	b, _, okB := fuzzyMatch("rw", "Review diff")
	if !okA || !okB {
		t.Fatal("both should match")
	}
	if a <= b {
		t.Fatalf("score(Refresh worktrees)=%d should beat score(Review diff)=%d", a, b)
	}
	if _, _, ok := fuzzyMatch("zzz", "Review diff"); ok {
		t.Fatal("zzz should not match")
	}
}

func paletteModel() *Model {
	return newTestModel(100, 30,
		entry{wt: worktree.Worktree{Path: "/tmp/project", Branch: "main", IsMain: true}, agent: agent.New()},
		entry{wt: worktree.Worktree{Path: "/tmp/feat-a", Branch: "feat/a"}, agent: agent.NewWithState(agent.StatusRunning, "work")},
	)
}

func TestPaletteListsEveryKeyedCommand(t *testing.T) {
	m := paletteModel()
	items := m.filterCommands("", false)
	titles := map[string]bool{}
	for _, it := range items {
		titles[it.cmd.title] = true
	}
	for _, c := range m.commands() {
		if c.in(inDash) && !titles[c.title] {
			t.Errorf("palette is missing %q", c.title)
		}
	}
}

func TestPaletteRunsCommandAndShowsReasonForDisabled(t *testing.T) {
	m := paletteModel()
	m.handleKey(keyMsg("ctrl+p"))
	if m.mode != modePalette {
		t.Fatalf("ctrl+p mode = %v, want palette", m.mode)
	}
	typeText(m, "reply")
	view := m.View()
	if !strings.Contains(view, "no agent") || !strings.Contains(view, "n/a") {
		t.Fatalf("disabled command should show why:\n%s", view)
	}
	m.handleKey(keyMsg("enter"))
	if m.mode != modePalette {
		t.Fatal("enter on a disabled command keeps the palette open")
	}

	for range "reply" {
		m.handleKey(keyMsg("backspace"))
	}
	typeText(m, "new wor")
	m.handleKey(keyMsg("enter"))
	if m.mode != modeNewWorktree {
		t.Fatalf("running \"New worktree\" from the palette: mode = %v", m.mode)
	}
}

func TestColonOpensPaletteAndEscReturns(t *testing.T) {
	m := paletteModel()
	m.handleKey(keyMsg(":"))
	if m.mode != modePalette {
		t.Fatalf(": mode = %v, want palette", m.mode)
	}
	m.handleKey(keyMsg("esc"))
	if m.mode != modeNormal {
		t.Fatalf("esc mode = %v, want normal", m.mode)
	}
}

func TestPaletteThemeCommandOpensPicker(t *testing.T) {
	orig := saveTheme
	saveTheme = func(string) error { return nil }
	defer func() { saveTheme = orig }()

	m := paletteModel()
	m.handleKey(keyMsg("ctrl+p"))
	typeText(m, "theme")
	m.handleKey(keyMsg("enter"))
	if m.mode != modeThemePicker {
		t.Fatalf("\"Change theme…\" should open the picker, mode = %v", m.mode)
	}
}
