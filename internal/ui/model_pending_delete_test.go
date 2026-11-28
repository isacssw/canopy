package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/worktree"
)

func newPendingDeleteTestModel() *Model {
	m := newTestModel(100, 30,
		entry{wt: worktree.Worktree{Path: "/tmp/wt-a", Branch: "feat/a"}, agent: agent.New()},
		entry{wt: worktree.Worktree{Path: "/tmp/wt-b", Branch: "feat/b"}, agent: agent.New()},
	)
	m.pendingDelete = &pendingDeleteState{wtPath: "/tmp/wt-a", branch: "feat/a", ag: agent.New(), secsLeft: 5}
	return m
}

func TestPendingDeleteAllowsNavigation(t *testing.T) {
	m := newPendingDeleteTestModel()

	m.handleKey(tea.KeyMsg{Type: tea.KeyDown})
	if m.cursor != 1 {
		t.Fatalf("expected cursor to move down to 1, got %d", m.cursor)
	}

	if m.pendingDelete == nil {
		t.Fatal("expected pending delete to stay active after navigation")
	}

	m.handleKey(tea.KeyMsg{Type: tea.KeyUp})
	if m.cursor != 0 {
		t.Fatalf("expected cursor to move back up to 0, got %d", m.cursor)
	}
}

func TestPendingDeleteUndoCancelsDelete(t *testing.T) {
	m := newPendingDeleteTestModel()

	m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})

	if m.pendingDelete != nil {
		t.Fatal("expected pending delete to be cleared after undo")
	}
	if m.mode != modeNormal {
		t.Fatalf("expected modeNormal after undo, got %v", m.mode)
	}
	if !strings.Contains(m.renderFooter(), "delete undone") {
		t.Fatalf("footer = %q, want it to confirm the undo", m.renderFooter())
	}
}

func TestPendingDeleteDoesNotSwallowOtherKeys(t *testing.T) {
	m := newPendingDeleteTestModel()
	m.handleKey(keyMsg("n"))
	if m.pendingDelete == nil {
		t.Fatal("n must not undo a pending delete")
	}
	if m.mode != modeNewWorktree {
		t.Fatalf("n during the countdown should open new worktree, mode = %v", m.mode)
	}
}

func TestQuitDuringPendingDeleteAsksTwice(t *testing.T) {
	m := newPendingDeleteTestModel()
	if _, cmd := m.handleKey(keyMsg("q")); cmd == nil || !strings.Contains(m.renderFooter(), "q again") {
		t.Fatalf("first q should warn instead of quitting, footer = %q", m.renderFooter())
	}
	if !m.quitArmed {
		t.Fatal("first q should arm quit")
	}
}
