package ui

import (
	"strings"

	"github.com/charmbracelet/bubbles/key"
)

// keyMap is the one place keys are defined. Each binding's help text is its
// single short label: the footer, the `?` guide, the command palette,
// `canopy --help` and the README table all use it (tests check that), so an
// action is called the same thing everywhere.
type keyMap struct {
	// Moving around
	Move        key.Binding // j/k as one row in the guide; Up and Down do the work
	Scroll      key.Binding // J/K as one row in the guide
	Up          key.Binding
	Down        key.Binding
	NextWaiting key.Binding
	ScrollUp    key.Binding
	ScrollDown  key.Binding
	Follow      key.Binding // back to the live end of the output
	SwitchPane  key.Binding // narrow windows: list ↔ output

	// The selected worktree
	Primary key.Binding // attach when an agent runs, otherwise run
	Answer  key.Binding // pick an option in the agent's numbered menu
	Run     key.Binding
	Attach  key.Binding
	Send    key.Binding
	Kill    key.Binding
	Diff    key.Binding
	Open    key.Binding
	New     key.Binding
	Delete  key.Binding
	Undo    key.Binding
	Refresh key.Binding

	// Canopy
	Palette key.Binding
	Theme   key.Binding
	Help    key.Binding
	Quit    key.Binding

	// Reviewing a diff (in the output pane)
	DiffFile   key.Binding
	DiffPage   key.Binding
	DiffTop    key.Binding
	DiffBottom key.Binding
	DiffEdit   key.Binding
	DiffClose  key.Binding
}

func newKeyMap() keyMap {
	b := func(keys []string, k, label string) key.Binding {
		return key.NewBinding(key.WithKeys(keys...), key.WithHelp(k, label))
	}
	return keyMap{
		Move:        b([]string{"j", "k", "down", "up"}, "j/k", "move"),
		Scroll:      b([]string{"J", "K"}, "J/K", "scroll"),
		Up:          b([]string{"k", "up"}, "k/↑", "up"),
		Down:        b([]string{"j", "down"}, "j/↓", "down"),
		NextWaiting: b([]string{"w"}, "w", "next waiting"),
		ScrollUp:    b([]string{"K", "pgup"}, "K/pgup", "scroll up"),
		ScrollDown:  b([]string{"J", "pgdown"}, "J/pgdn", "scroll down"),
		Follow:      b([]string{"G"}, "G", "live"),
		SwitchPane:  b([]string{"tab"}, "tab", "list/output"),

		Primary: b([]string{"enter"}, "⏎", "attach / run"),
		Answer:  b([]string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}, "1–9", "answer"),
		Run:     b([]string{"r"}, "r", "run"),
		Attach:  b([]string{"a"}, "a", "attach"),
		Send:    b([]string{"i"}, "i", "reply"),
		Kill:    b([]string{"x"}, "x", "stop"),
		Diff:    b([]string{"d"}, "d", "diff"),
		Open:    b([]string{"o"}, "o", "editor"),
		New:     b([]string{"n"}, "n", "new"),
		Delete:  b([]string{"D"}, "D", "delete"),
		Undo:    b([]string{"u", "esc"}, "u", "undo"),
		Refresh: b([]string{"R"}, "R", "refresh"),

		Palette: b([]string{"ctrl+p", ":"}, "ctrl+p", "commands"),
		Theme:   b([]string{"t"}, "t", "theme"),
		Help:    b([]string{"?"}, "?", "help"),
		Quit:    b([]string{"q", "ctrl+c"}, "q", "quit"),

		DiffFile:   b([]string{"]", "["}, "[ ]", "file"),
		DiffPage:   b([]string{"J", "K", "pgdown", "pgup"}, "J/K", "scroll"),
		DiffTop:    b([]string{"g"}, "g", "top"),
		DiffBottom: b([]string{"G"}, "G", "bottom"),
		DiffEdit:   b([]string{"e"}, "e", "edit"),
		DiffClose:  b([]string{"esc", "q", "d"}, "esc", "back"),
	}
}

// keyGroup is a titled list of bindings.
type keyGroup struct {
	Title    string
	Bindings []key.Binding
}

// guideGroups are the keys the `?` guide teaches: the core loop. The rest is
// in the command palette and `canopy --help`.
func (k keyMap) guideGroups() []keyGroup {
	return []keyGroup{
		{"Move", []key.Binding{k.Move, k.Scroll, k.NextWaiting}},
		{"Agents", []key.Binding{k.Primary, k.Answer, k.Send, k.Kill}},
		{"Worktrees", []key.Binding{k.New, k.Diff, k.Open, k.Delete}},
		{"Canopy", []key.Binding{k.Palette, k.Theme, k.Quit}},
	}
}

// diffKeys are the keys shown on the guide's "In a diff" line.
func (k keyMap) diffKeys() []key.Binding {
	return []key.Binding{as(k.Move, "worktree"), k.DiffFile, k.DiffEdit, k.Delete, k.DiffClose}
}

// helpGroups is every binding, for `canopy --help` and the README.
func (k keyMap) helpGroups() []keyGroup {
	return []keyGroup{
		{"Move", []key.Binding{k.Up, k.Down, k.NextWaiting, k.ScrollDown, k.ScrollUp, k.Follow, k.SwitchPane}},
		{"Agents", []key.Binding{k.Primary, k.Answer, k.Run, k.Attach, k.Send, k.Kill}},
		{"Worktrees", []key.Binding{k.New, k.Diff, k.Open, k.Delete, k.Undo, k.Refresh}},
		{"Reviewing a diff", []key.Binding{k.DiffFile, k.DiffPage, k.DiffTop, k.DiffBottom, k.DiffEdit, k.DiffClose}},
		{"Canopy", []key.Binding{k.Palette, k.Theme, k.Help, k.Quit}},
	}
}

// HelpText renders every key binding as plain text for `canopy --help`.
func HelpText() string {
	var b strings.Builder
	for _, g := range newKeyMap().helpGroups() {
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
