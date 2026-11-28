package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
)

// keyMap is the one place keys are defined. The footer, the `?` guide, the
// command palette, `canopy --help` and the README table are all generated from
// it or checked against it, so they can't drift apart.
type keyMap struct {
	// Dashboard: moving around
	Up          key.Binding
	Down        key.Binding
	NextWaiting key.Binding
	ScrollUp    key.Binding
	ScrollDown  key.Binding
	SwitchPane  key.Binding // narrow terminals: list ↔ output
	Follow      key.Binding // back to the live end of the output

	// Dashboard: actions on the selected worktree
	Primary key.Binding // attach when an agent runs, otherwise run
	Run     key.Binding
	Attach  key.Binding
	Send    key.Binding
	Kill    key.Binding
	Diff    key.Binding
	Open    key.Binding
	New     key.Binding
	Delete  key.Binding
	Refresh key.Binding

	// App
	Palette key.Binding
	Theme   key.Binding
	Help    key.Binding
	Quit    key.Binding

	// Diff view
	DiffFocus  key.Binding
	DiffPage   key.Binding
	DiffTop    key.Binding
	DiffBottom key.Binding
	DiffEdit   key.Binding
	DiffClose  key.Binding

	// Delete countdown
	Undo key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Up:          key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("↑/k", "up")),
		Down:        key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("↓/j", "down")),
		NextWaiting: key.NewBinding(key.WithKeys("w"), key.WithHelp("w", "next waiting agent")),
		ScrollUp:    key.NewBinding(key.WithKeys("K", "pgup"), key.WithHelp("K/pgup", "scroll output up")),
		ScrollDown:  key.NewBinding(key.WithKeys("J", "pgdown"), key.WithHelp("J/pgdn", "scroll output down")),
		Follow:      key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "back to live output")),
		SwitchPane:  key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "list ↔ output")),

		Primary: key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "attach / run")),
		Run:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "run")),
		Attach:  key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "attach")),
		Send:    key.NewBinding(key.WithKeys("i"), key.WithHelp("i", "reply to waiting agent")),
		Kill:    key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "stop agent")),
		Diff:    key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "review diff")),
		Open:    key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "open in editor")),
		New:     key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new worktree")),
		Delete:  key.NewBinding(key.WithKeys("D"), key.WithHelp("D", "delete worktree")),
		Refresh: key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "refresh list")),

		Palette: key.NewBinding(key.WithKeys("ctrl+p", ":"), key.WithHelp("ctrl+p/:", "commands")),
		Theme:   key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "change theme")),
		Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "guide & keys")),
		Quit:    key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit · agents keep running")),

		DiffFocus:  key.NewBinding(key.WithKeys("tab", "enter"), key.WithHelp("tab", "switch files/patch")),
		DiffPage:   key.NewBinding(key.WithKeys("J", "K", "pgdown", "pgup"), key.WithHelp("J/K", "scroll patch faster")),
		DiffTop:    key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "top of patch")),
		DiffBottom: key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "bottom of patch")),
		DiffEdit:   key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit file at change")),
		DiffClose:  key.NewBinding(key.WithKeys("esc", "q", "d"), key.WithHelp("esc", "back to agents")),

		Undo: key.NewBinding(key.WithKeys("u", "esc"), key.WithHelp("u", "undo delete")),
	}
}

// keyGroup is a titled list of bindings, used by the guide and `--help`.
type keyGroup struct {
	Title    string
	Bindings []key.Binding
}

// guideGroups lists every binding, grouped the way the guide shows them.
func (k keyMap) guideGroups() []keyGroup {
	return []keyGroup{
		{"Move", []key.Binding{k.Up, k.Down, k.NextWaiting, k.ScrollDown, k.ScrollUp, k.Follow, k.SwitchPane}},
		{"Agents", []key.Binding{k.Primary, k.Run, k.Attach, k.Send, k.Kill}},
		{"Worktrees", []key.Binding{k.New, k.Diff, k.Open, k.Delete, k.Undo, k.Refresh}},
		{"Diff view", []key.Binding{k.DiffFocus, k.DiffPage, k.DiffTop, k.DiffBottom, k.DiffEdit, k.DiffClose}},
		{"Canopy", []key.Binding{k.Palette, k.Theme, k.Help, k.Quit}},
	}
}

// HelpText renders every key binding as plain text for `canopy --help`.
func HelpText() string {
	var b strings.Builder
	for _, g := range newKeyMap().guideGroups() {
		b.WriteString("  " + g.Title + "\n")
		for _, kb := range g.Bindings {
			h := kb.Help()
			b.WriteString("    " + padRight(h.Key, 10) + " " + h.Desc + "\n")
		}
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func padRight(s string, w int) string {
	n := len([]rune(s))
	if n >= w {
		return s
	}
	return s + strings.Repeat(" ", w-n)
}
