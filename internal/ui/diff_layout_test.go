package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/isacssw/canopy/internal/worktree"
)

func TestSyncDiffViewportUsesPanelContentArea(t *testing.T) {
	m := newTestModel(120, 30)
	m.mode = modeDiff
	m.diffFiles = []worktree.DiffFile{
		{Name: "README.md", Patch: "diff --git a/README.md b/README.md\n@@ -1 +1 @@\n-old\n+new\n"},
	}

	m.syncDiffViewport()

	// 120 wide: the file list fits its one short name (26), a 1-column divider,
	// then the patch pane with 3 cells of left and 1 of right padding.
	if got, want := m.diffFileVP.Width, 120-26-1-4; got != want {
		t.Fatalf("diff viewport width = %d, want %d", got, want)
	}
	// 30 tall: header, footer and the gap above it take 3 lines; a blank row, the
	// pane title and the gap under it 3 more.
	if got, want := m.diffFileVP.Height, 30-6; got != want {
		t.Fatalf("diff viewport height = %d, want %d", got, want)
	}
}

func TestRenderDiffKeepsCrowdedLayoutWithinTerminalBounds(t *testing.T) {
	m := newTestModel(120, 18)
	m.mode = modeDiff
	m.diffFiles = []worktree.DiffFile{
		{
			Name:   "testdata/diff-crowding/17-an-extremely-long-file-name-designed-to-push-the-file-list-title-stats-and-selection-row-together-for-visual-inspection.md",
			Status: "?",
			Added:  4,
			Patch:  "diff --git a/fixture b/fixture\n@@ -0,0 +1,3 @@\n+alpha\n+beta\n+gamma\n",
		},
		{
			Name:   "testdata/diff-crowding/nested/even-deeper/12-layout-regression-candidate-c.md",
			Status: "?",
			Added:  3,
			Patch:  "diff --git a/fixture2 b/fixture2\n@@ -0,0 +1,2 @@\n+one\n+two\n",
		},
	}

	m.syncDiffViewport()
	view := m.View()

	if got, want := lipgloss.Height(view), m.height; got != want {
		t.Fatalf("rendered diff height = %d, want %d", got, want)
	}
	if !strings.Contains(view, "+alpha") {
		t.Fatal("expected patch pane content to remain visible in crowded diff view")
	}
	if !strings.Contains(view, "…") {
		t.Fatal("expected crowded diff view to truncate long file names")
	}
	for _, line := range strings.Split(view, "\n") {
		if w := lipgloss.Width(line); w > m.width {
			t.Fatalf("rendered line width = %d, exceeds terminal width %d\nline: %q", w, m.width, line)
		}
	}
}
