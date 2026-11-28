package ui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/worktree"
)

var update = flag.Bool("update", false, "rewrite golden files in testdata/")

// assertFrame checks that view is exactly w×h, so nothing wraps or scrolls.
func assertFrame(t *testing.T, view string, w, h int) {
	t.Helper()
	lines := strings.Split(view, "\n")
	if len(lines) != h {
		t.Fatalf("view has %d lines, want %d:\n%s", len(lines), h, view)
	}
	for i, l := range lines {
		if got := ansi.StringWidth(l); got != w {
			t.Fatalf("line %d is %d cells wide, want %d: %q", i, got, w, ansi.Strip(l))
		}
	}
}

// previewSnapshot is placeholder agent output.
const previewSnapshot = "\x1b[32m●\x1b[0m Update(internal/http/client.go)\n" +
	"  ⎿  Updated with \x1b[32m18 additions\x1b[0m and \x1b[31m3 removals\x1b[0m\n\n" +
	"\x1b[1mEdit file internal/http/retry.go?\x1b[0m\n" +
	"❯ 1. Yes\n  2. No, tell the agent what to do"

func demoEntries() []entry {
	return []entry{
		{wt: worktree.Worktree{Path: "/tmp/project", Branch: "main", IsMain: true}, agent: agent.NewWithState(agent.StatusIdle, "")},
		{wt: worktree.Worktree{Path: "/tmp/feat-retry", Branch: "feat/retry-backoff", BaseBranch: "main"},
			agent: agent.NewWithState(agent.StatusWaiting, previewSnapshot), unread: true},
		{wt: worktree.Worktree{Path: "/tmp/fix-login", Branch: "fix/login-timeout", BaseBranch: "main"},
			agent: agent.NewWithState(agent.StatusRunning, "✶ Thinking…")},
		{wt: worktree.Worktree{Path: "/tmp/feat-dark", Branch: "feat/a-very-long-branch-name-for-dark-mode-support", BaseBranch: "main"},
			agent: agent.NewWithState(agent.StatusDone, "")},
		{wt: worktree.Worktree{Path: "/tmp/chore-deps", Branch: "chore/deps", BaseBranch: "main"},
			agent: agent.NewWithState(agent.StatusError, "")},
	}
}

func TestEveryScreenFitsTheTerminalExactly(t *testing.T) {
	sizes := [][2]int{{200, 60}, {120, 34}, {100, 30}, {80, 24}, {70, 20}, {60, 18}, {50, 14}, {44, 10}, {30, 8}}
	setups := map[string]func(m *Model){
		"dashboard":    func(m *Model) {},
		"guide":        func(m *Model) { m.handleKey(keyMsg("?")) },
		"palette":      func(m *Model) { m.handleKey(keyMsg("ctrl+p")) },
		"theme":        func(m *Model) { m.handleKey(keyMsg("t")) },
		"new":          func(m *Model) { m.handleKey(keyMsg("n")) },
		"reply":        func(m *Model) { m.handleKey(keyMsg("j")); m.handleKey(keyMsg("i")) },
		"delete":       func(m *Model) { m.handleKey(keyMsg("j")); m.handleKey(keyMsg("D")) },
		"reply-prompt": func(m *Model) { m.handleKey(keyMsg("w")); m.handleKey(keyMsg("i")) },
		"diff": func(m *Model) {
			m.Update(diffReadyMsg{branch: "feat/retry-backoff", result: worktree.DiffResult{Files: []worktree.DiffFile{
				{Name: "internal/http/client.go", Status: "M", Added: 5, Removed: 1, Patch: "@@ -1,3 +1,7 @@\n package http\n+import \"time\""},
			}}})
		},
		"empty": func(m *Model) { m.entries = nil; m.cursor = 0 },
	}
	for name, setup := range setups {
		for _, sz := range sizes {
			m := newTestModel(sz[0], sz[1], demoEntries()...)
			setup(m)
			assertFrame(t, m.View(), sz[0], sz[1])
			if t.Failed() {
				t.Fatalf("%s at %dx%d", name, sz[0], sz[1])
			}
		}
	}
}

func TestTooSmallTerminalSaysSo(t *testing.T) {
	m := newTestModel(30, 8, demoEntries()...)
	if v := m.View(); !strings.Contains(v, "Window too small") {
		t.Fatalf("view = %q", v)
	}
}

func TestEmptyStatesTellYouWhatToDoNext(t *testing.T) {
	cases := []struct {
		status agent.Status
		want   []string
	}{
		{agent.StatusIdle, []string{"No agent running", "⏎ run"}},
		{agent.StatusDone, []string{"Finished", "⏎ run"}},
		{agent.StatusError, []string{"Exited", "⏎ run"}},
	}
	for _, tc := range cases {
		m := newTestModel(110, 30, entry{wt: worktree.Worktree{Path: "/tmp/feat-x", Branch: "feat/x", BaseBranch: "main"}, agent: agent.NewWithState(tc.status, "")})
		v := ansi.Strip(m.View())
		for _, w := range tc.want {
			if !strings.Contains(v, w) {
				t.Errorf("%s: missing %q:\n%s", tc.status, w, v)
			}
		}
	}
	m := newTestModel(110, 30, entry{wt: worktree.Worktree{Path: "/tmp/project", Branch: "main", IsMain: true}, agent: agent.New()})
	if v := ansi.Strip(m.View()); !strings.Contains(v, "No agents yet") || !strings.Contains(v, "n new") {
		t.Errorf("fresh repo should show the welcome:\n%s", v)
	}
}

func TestNoColorKeepsFocusVisible(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m := newTestModel(100, 24, demoEntries()...)
	v := m.View()
	if !strings.Contains(v, "\x1b[7m") && !strings.Contains(v, ";7m") {
		t.Fatalf("NO_COLOR view should mark the selection with reverse video:\n%q", v)
	}
	for _, sym := range []string{"▲", "●", "✓", "✗"} {
		if !strings.Contains(ansi.Strip(v), sym) {
			t.Fatalf("state symbol %s missing under NO_COLOR", sym)
		}
	}
}

func TestPaintThemeRestoresColoursAfterAnyReset(t *testing.T) {
	bg, fg := "<BG>", "<FG>"
	cases := map[string]string{
		"\x1b[0m":          bg + fg,
		"\x1b[m":           bg + fg,
		"\x1b[0;32m":       bg, // the agent's green stays
		"\x1b[1;49m":       bg,
		"\x1b[39;49m":      bg + fg,
		"\x1b[39m":         fg,
		"\x1b[38;5;0m":     "", // colour index 0, not a reset
		"\x1b[48;2;0;0;0m": "",
	}
	for seq, want := range cases {
		if got := restoreAfter(seq, bg, fg); got != want {
			t.Errorf("restoreAfter(%q) = %q, want %q", seq, got, want)
		}
	}
}

func TestDiffPatchHidesGitPlumbing(t *testing.T) {
	got := stripDiffHeader("diff --git a/x b/x\nindex 1..2 100644\n--- a/x\n+++ b/x\n@@ -1 +1 @@\n-a\n+b")
	if got != "@@ -1 +1 @@\n-a\n+b" {
		t.Fatalf("stripDiffHeader() = %q", got)
	}
}

func TestGuideFitsA120x34Window(t *testing.T) {
	m := newTestModel(120, 34, demoEntries()...)
	m.handleKey(keyMsg("?"))
	if v := ansi.Strip(m.View()); strings.Contains(v, "↓ more") || !strings.Contains(v, "quit") {
		t.Fatalf("guide should fit 120×34 without scrolling:\n%s", v)
	}
}

func TestWaitingMessageOnlyWhenRowIsOffScreen(t *testing.T) {
	ag := agent.NewWithState(agent.StatusWaiting, "x")
	m := newTestModel(100, 30,
		entry{wt: worktree.Worktree{Path: "/tmp/a", Branch: "feat/a"}, agent: agent.NewWithState(agent.StatusRunning, "x")},
		entry{wt: worktree.Worktree{Path: "/tmp/b", Branch: "feat/b"}, agent: ag, prevStatus: agent.StatusRunning},
	)
	m.Update(agentChangedMsg{wtPath: "/tmp/b"})
	if m.toast.text != "" {
		t.Fatalf("a visible row's ▲ is enough; got message %q", m.toast.text)
	}
}

func TestGoldenScreens(t *testing.T) {
	screens := map[string]func() *Model{
		"dashboard_120x34": func() *Model {
			m := newTestModel(120, 34, demoEntries()...)
			m.handleKey(keyMsg("j"))
			return m
		},
		"dashboard_80x24":   func() *Model { return newTestModel(80, 24, demoEntries()...) },
		"single_pane_56x18": func() *Model { return newTestModel(56, 18, demoEntries()...) },
		"palette_100x30": func() *Model {
			m := newTestModel(100, 30, demoEntries()...)
			m.handleKey(keyMsg("ctrl+p"))
			typeText(m, "di")
			return m
		},
		"guide_100x40": func() *Model {
			m := newTestModel(100, 40, demoEntries()...)
			m.handleKey(keyMsg("?"))
			return m
		},
	}
	for name, build := range screens {
		got := stripTrailing(ansi.Strip(build().View()))
		path := filepath.Join("testdata", name+".golden")
		if *update {
			if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v (run go test ./internal/ui -run Golden -update)", name, err)
		}
		if got != string(want) {
			t.Errorf("%s changed; run go test ./internal/ui -run Golden -update and review the diff\n--- got\n%s", name, got)
		}
	}
}

func stripTrailing(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n") + "\n"
}

func TestCleanSnapshotDropsPaneDeadLine(t *testing.T) {
	got, exit := cleanSnapshot("✗ API error\n\n\n\nPane is dead (status 1, Sat Nov 28 02:49:16 2026)")
	if got != "✗ API error" || exit != "status 1" {
		t.Fatalf("cleanSnapshot() = %q, %q", got, exit)
	}
	m := newTestModel(110, 24, entry{wt: worktree.Worktree{Path: "/tmp/x", Branch: "feat/x"},
		agent: agent.NewWithState(agent.StatusError, "✗ API error\n\nPane is dead (status 1, Sat Nov 28 02:49:16 2026)")})
	v := ansi.Strip(m.View())
	if strings.Contains(v, "Pane is dead") || !strings.Contains(v, "✗ API error") {
		t.Fatalf("error output should show the agent's output and its exit status:\n%s", v)
	}
}

func TestNarrowOutputShowsStateAndExitCode(t *testing.T) {
	m := newTestModel(56, 18, entry{wt: worktree.Worktree{Path: "/tmp/x", Branch: "feat/x"},
		agent: agent.NewWithState(agent.StatusError, "✗ API error\n\nPane is dead (status 1, Sat Nov 28 02:49:16 2026)")})
	m.handleKey(keyMsg("tab"))
	if v := ansi.Strip(m.View()); !strings.Contains(v, "✗ feat/x") || !strings.Contains(v, "exit 1") {
		t.Fatalf("alone, the output pane should name the agent, its state and exit code:\n%s", v)
	}
}

func TestNumberedMenuAnswersFromTheDashboard(t *testing.T) {
	if n := menuOptions(previewSnapshot); n != 2 {
		t.Fatalf("menuOptions() = %d, want 2", n)
	}
	if n := menuOptions("● thinking\n✓ done"); n != 0 {
		t.Fatalf("plain output is not a menu, got %d", n)
	}
	m := newTestModel(120, 30, demoEntries()...)
	m.handleKey(keyMsg("j")) // feat/retry-backoff, waiting on a 2-option menu
	if f := ansi.Strip(m.renderFooter()); !strings.Contains(f, "1–2 answer") {
		t.Fatalf("footer should offer the menu's numbers: %q", f)
	}
	m.handleKey(keyMsg("3"))
	if !strings.Contains(m.toast.text, "no option 3") {
		t.Fatalf("an option the menu doesn't have should say so, got %q", m.toast.text)
	}
}

func TestDeleteWorksFromTheDiffAndOtherKeysLeaveIt(t *testing.T) {
	m := newTestModel(120, 30, demoEntries()...)
	m.handleKey(keyMsg("j"))
	m.Update(diffReadyMsg{path: "/tmp/feat-retry", branch: "feat/retry-backoff", result: worktree.DiffResult{Files: []worktree.DiffFile{
		{Name: "a.go", Status: "M", Added: 1, Patch: "@@ -1 +1 @@\n-a\n+b"},
	}}})
	if m.mode != modeDiff {
		t.Fatalf("mode = %v, want the diff", m.mode)
	}
	m.handleKey(keyMsg("D"))
	if m.pendingDelete == nil || m.pendingDelete.wtPath != "/tmp/feat-retry" {
		t.Fatal("D in the diff should start deleting the reviewed worktree")
	}
	m.handleKey(keyMsg("u"))
	m.handleKey(keyMsg("i"))
	if m.mode != modeSendInput {
		t.Fatalf("i in the diff should open the reply prompt, mode = %v", m.mode)
	}
}

func TestEnterRunsAnExitedAgentInsteadOfAttaching(t *testing.T) {
	m := newTestModel(120, 30, demoEntries()...)
	m.handleKey(keyMsg("j"))
	m.handleKey(keyMsg("j"))
	m.handleKey(keyMsg("j")) // feat/a-very-long…: done
	if f := ansi.Strip(m.renderFooter()); !strings.Contains(f, "⏎ run") {
		t.Fatalf("a finished agent's ⏎ should say run: %q", f)
	}
}

func TestRestoreAfterEmptyParamIsReset(t *testing.T) {
	if got := restoreAfter("\x1b[;32m", "B", "F"); got != "B" {
		t.Fatalf("restoreAfter(\\x1b[;32m) = %q, want only the background back", got)
	}
}

func TestListOverflowAlwaysShowsMore(t *testing.T) {
	var es []entry
	for i := 0; i < 40; i++ {
		es = append(es, entry{wt: worktree.Worktree{Path: fmt.Sprintf("/tmp/wt-%d", i), Branch: fmt.Sprintf("feat/x-%d", i)}, agent: agent.New()})
	}
	for _, h := range []int{24, 25, 34, 35} {
		m := newTestModel(100, h, es...)
		if v := ansi.Strip(m.View()); !strings.Contains(v, "more") {
			t.Fatalf("height %d: overflowing list should say how many more:\n%s", h, v)
		}
	}
}

func TestDeleteCountdownKeepsYourViewAndIgnoresStaleTicks(t *testing.T) {
	m := newTestModel(100, 30, demoEntries()...)
	m.handleKey(keyMsg("j"))
	m.handleKey(keyMsg("D"))
	if f := ansi.Strip(m.renderFooter()); !strings.Contains(f, "u undo") || strings.Contains(f, "r run") {
		t.Fatalf("while its row is being deleted the footer should only offer undo: %q", f)
	}
	first := m.pendingDelete.id
	m.handleKey(keyMsg("u"))
	m.handleKey(keyMsg("D"))
	m.Update(deleteCountdownMsg{id: first, secsLeft: 0})
	if m.pendingDelete == nil {
		t.Fatal("a tick from the undone delete must not run the new one")
	}
	m.handleKey(keyMsg("?"))
	m.pendingDelete.secsLeft = 0
	m.executePendingDelete()
	if m.mode != modeHelp {
		t.Fatalf("the delete finishing must not close the guide, mode = %v", m.mode)
	}
}

func TestDiffPatchHasNoEllipsisColumn(t *testing.T) {
	m := newTestModel(120, 30, entry{wt: worktree.Worktree{Path: "/tmp/x", Branch: "feat/x"}, agent: agent.New()})
	m.Update(diffReadyMsg{branch: "feat/x", result: worktree.DiffResult{Files: []worktree.DiffFile{
		{Name: "a.go", Status: "M", Added: 1, Patch: "@@ -1 +1 @@\n-a\n+b"},
	}}})
	for i, l := range strings.Split(ansi.Strip(m.View()), "\n") {
		if strings.Contains(l, "…") {
			t.Fatalf("line %d of a short patch is truncated: %q", i, l)
		}
	}
}

func TestThemeChangeRecoloursOpenDiff(t *testing.T) {
	m := newTestModel(120, 30, entry{wt: worktree.Worktree{Path: "/tmp/x", Branch: "feat/x"}, agent: agent.New()})
	m.Update(diffReadyMsg{branch: "feat/x", result: worktree.DiffResult{Files: []worktree.DiffFile{
		{Name: "a.go", Status: "M", Added: 1, Patch: "@@ -1 +1 @@\n-a\n+b"},
	}}})
	m.handleKey(keyMsg("t"))
	m.handleKey(keyMsg("j")) // preview canopy-light
	if m.diffFileVP.View() == "" || !strings.Contains(colorDiff("+b", m.theme), "") {
		t.Fatal("diff should stay rendered")
	}
	want := colorDiff("@@ -1 +1 @@\n-a\n+b", m.theme)
	if !strings.Contains(m.diffFileVP.View(), strings.Split(want, "\n")[2]) {
		t.Fatalf("diff patch kept the previous theme's colours")
	}
}

func TestActionsOnTheDeletingRowAreBlocked(t *testing.T) {
	m := newTestModel(100, 30, demoEntries()...)
	m.handleKey(keyMsg("j"))
	m.handleKey(keyMsg("D"))
	if _, cmd := m.handleKey(keyMsg("enter")); cmd == nil || m.toast.text != "deleting · u undo" {
		t.Fatalf("enter on the row being deleted should be refused, toast = %q", m.toast.text)
	}
}

func TestHeaderFlagsOnlyWaitingAgentsOutOfView(t *testing.T) {
	es := demoEntries() // feat/retry-backoff (index 1) is waiting
	m := newTestModel(100, 30, es...)
	if h := ansi.Strip(strings.Split(m.View(), "\n")[0]); strings.Contains(h, "▲") {
		t.Fatalf("every row is visible, the header should stay quiet: %q", h)
	}
	for i := 0; i < 20; i++ {
		es = append(es, entry{wt: worktree.Worktree{Path: fmt.Sprintf("/tmp/z-%d", i), Branch: fmt.Sprintf("z/%02d", i)}, agent: agent.New()})
	}
	es = append(es, entry{wt: worktree.Worktree{Path: "/tmp/zz", Branch: "zz/last"}, agent: agent.NewWithState(agent.StatusWaiting, "?")})
	m = newTestModel(100, 14, es...)
	if h := ansi.Strip(strings.Split(m.View(), "\n")[0]); !strings.Contains(h, "▲ 1  w") {
		t.Fatalf("a waiting agent below the fold should show in the header: %q", h)
	}
}

func TestDiffKeepsUnboundKeysAndEscUndoesADelete(t *testing.T) {
	m := newTestModel(120, 30, demoEntries()...)
	m.handleKey(keyMsg("j"))
	m.Update(diffReadyMsg{path: "/tmp/feat-retry", branch: "feat/retry-backoff", result: worktree.DiffResult{Files: []worktree.DiffFile{
		{Name: "a.go", Status: "M", Added: 1, Patch: "@@ -1 +1 @@\n-a\n+b"},
	}}})
	m.handleKey(keyMsg("h"))
	if m.mode != modeDiff {
		t.Fatal("a key with no meaning must not close the diff")
	}
	m.handleKey(keyMsg("D"))
	m.handleKey(keyMsg("esc"))
	if m.pendingDelete != nil || m.mode != modeDiff {
		t.Fatalf("esc during a delete undoes it and keeps the diff (pending=%v mode=%v)", m.pendingDelete != nil, m.mode)
	}
	m.handleKey(keyMsg("2"))
	if m.mode != modeNormal {
		t.Fatal("a number in the diff shows the question instead of answering it blind")
	}
}

func TestOutputFitsAfterTheListGrows(t *testing.T) {
	m := newTestModel(120, 30) // sized before any worktree is known
	m.Update(worktreesRefreshedMsg{entries: []entry{
		{wt: worktree.Worktree{Path: "/tmp/x", Branch: "feat/a-rather-long-branch-name"}, agent: agent.NewWithState(agent.StatusRunning, "hello")},
	}})
	for i, l := range strings.Split(ansi.Strip(m.View()), "\n") {
		if strings.Contains(l, "…") {
			t.Fatalf("line %d is cut after the list widened: %q", i, l)
		}
	}
}
