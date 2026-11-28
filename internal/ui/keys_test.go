package ui

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/key"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/worktree"
)

// Every binding is in `canopy --help` (the full reference); the guide teaches
// only the core loop and stays short.
func TestHelpListsEveryBindingAndGuideStaysShort(t *testing.T) {
	k := newKeyMap()
	listed := map[string]bool{}
	for _, g := range k.helpGroups() {
		for _, b := range g.Bindings {
			listed[b.Help().Key+"|"+b.Help().Desc] = true
		}
	}
	v := reflect.ValueOf(k)
	for i := 0; i < v.NumField(); i++ {
		name := v.Type().Field(i).Name
		b := v.Field(i).Interface().(key.Binding)
		if name != "Move" && !listed[b.Help().Key+"|"+b.Help().Desc] {
			t.Errorf("binding %s (%q) is missing from --help", name, b.Help().Key)
		}
	}
	n := 0
	for _, g := range k.guideGroups() {
		n += len(g.Bindings)
	}
	if n > 14 {
		t.Errorf("the guide teaches %d keys; keep it to the core loop (≤ 14)", n)
	}
}

// Each action has one label: the footer, palette and guide use the binding's own.
func TestOneLabelPerAction(t *testing.T) {
	m := paletteModel()
	for _, c := range m.commands() {
		if len(c.key.Keys()) == 0 {
			continue
		}
		want := c.key.Help().Desc
		if got := strings.ToLower(m.commandTitle(c)); got != want {
			t.Errorf("palette calls %q %q, the key says %q", c.key.Help().Key, got, want)
		}
	}
}

func TestHelpTextAndReadmeMatchKeymap(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	help := HelpText()
	for _, g := range newKeyMap().helpGroups() {
		for _, b := range g.Bindings {
			h := b.Help()
			if !strings.Contains(help, h.Key+" ") || !strings.Contains(help, h.Desc) {
				t.Errorf("--help is missing %q (%s)", h.Key, h.Desc)
			}
			if !strings.Contains(string(readme), "`"+h.Key+"`") {
				t.Errorf("README keybinds table is missing `%s` (%s)", h.Key, h.Desc)
			}
		}
	}
}

func TestGuideOverlayShowsLoopStatesAndKeys(t *testing.T) {
	m := newTestModel(120, 70, entry{wt: worktree.Worktree{Path: "/tmp/project", Branch: "main", IsMain: true}, agent: agent.New()})
	m.handleKey(keyMsg("?"))
	view := m.View()
	for _, want := range []string{"canopy", "needs you", "waiting", "Move", "Agents", "ctrl+p", "quit", "In a diff"} {
		if !strings.Contains(view, want) {
			t.Errorf("guide is missing %q:\n%s", want, view)
		}
	}
	m.handleKey(keyMsg("esc"))
	if m.mode != modeNormal {
		t.Fatalf("esc should close the guide, mode = %v", m.mode)
	}
}

func TestGuideScrollsWhenTallerThanTerminal(t *testing.T) {
	m := newTestModel(80, 24, entry{wt: worktree.Worktree{Path: "/tmp/project", Branch: "main", IsMain: true}, agent: agent.New()})
	m.handleKey(keyMsg("?"))
	if !strings.Contains(m.View(), "↓ more") {
		t.Fatal("a guide taller than the terminal should say there's more")
	}
	assertFrame(t, m.View(), 80, 24)
}

func TestKeyThatDoesNotApplySaysWhy(t *testing.T) {
	m := newTestModel(100, 30, entry{wt: worktree.Worktree{Path: "/tmp/project", Branch: "main", IsMain: true}, agent: agent.New()})
	cases := map[string]string{
		"i": "no agent",
		"x": "no agent running",
		"a": "no agent",
		"w": "none waiting",
		"D": "main can't be deleted",
	}
	for k, want := range cases {
		m.toast = toast{}
		_, cmd := m.handleKey(keyMsg(k))
		if cmd == nil || !strings.Contains(m.renderFooter(), want) {
			t.Errorf("key %q: footer = %q, want it to explain %q", k, m.renderFooter(), want)
		}
	}
}

func TestNextWaitingJumpsAndClearsBadge(t *testing.T) {
	m := newTestModel(100, 30,
		entry{wt: worktree.Worktree{Path: "/tmp/a", Branch: "feat/a"}, agent: agent.NewWithState(agent.StatusRunning, "x")},
		entry{wt: worktree.Worktree{Path: "/tmp/b", Branch: "feat/b"}, agent: agent.NewWithState(agent.StatusRunning, "x")},
		entry{wt: worktree.Worktree{Path: "/tmp/c", Branch: "feat/c"}, agent: agent.NewWithState(agent.StatusWaiting, "x"), unread: true},
	)
	m.handleKey(keyMsg("w"))
	if m.cursor != 2 || m.entries[2].unread {
		t.Fatalf("w: cursor = %d unread = %v, want 2 and cleared", m.cursor, m.entries[2].unread)
	}
}

func TestFooterFollowsSelectedAgentState(t *testing.T) {
	m := newTestModel(140, 30,
		entry{wt: worktree.Worktree{Path: "/tmp/a", Branch: "feat/a"}, agent: agent.NewWithState(agent.StatusWaiting, "x")},
		entry{wt: worktree.Worktree{Path: "/tmp/b", Branch: "feat/b"}, agent: agent.New()},
	)
	if f := m.renderFooter(); !strings.Contains(f, "reply") {
		t.Errorf("waiting agent footer = %q, want reply", f)
	}
	m.handleKey(keyMsg("j"))
	if f := m.renderFooter(); strings.Contains(f, "reply") || !strings.Contains(f, "run") {
		t.Errorf("idle agent footer = %q, want run and no reply", f)
	}
}
