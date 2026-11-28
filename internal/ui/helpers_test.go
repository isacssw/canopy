package ui

import (
	"errors"
	"os"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/isacssw/canopy/internal/config"
)

// newTestModel returns a dashboard model of size w×h with entries, using a
// placeholder config. It never touches tmux, git or ~/.config.
func newTestModel(w, h int, entries ...entry) *Model {
	m := New(&config.Config{
		RepoRoot: "/tmp/project",
		Agents:   []config.AgentProfile{{Name: "claude", Command: "claude"}},
	})
	m.entries = entries
	m.width, m.height = w, h
	m.resizePanels()
	return m
}

// keyMsg builds the key message Bubble Tea sends for a key name like "enter",
// "ctrl+p" or "j".
func keyMsg(k string) tea.KeyMsg {
	switch k {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "ctrl+p":
		return tea.KeyMsg{Type: tea.KeyCtrlP}
	case "backspace":
		return tea.KeyMsg{Type: tea.KeyBackspace}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
}

// typeText sends each rune of s as a key press.
func typeText(m *Model, s string) {
	for _, r := range s {
		m.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

// TestMain pins everything the views read from the environment, so tests (and
// golden files) don't depend on the machine running them.
func TestMain(m *testing.M) {
	os.Unsetenv("NO_COLOR")
	os.Unsetenv("NVIM")
	os.Unsetenv("CANOPY_REDUCE_MOTION")
	editorGetenv = func(string) string { return "" }
	editorLookPath = func(file string) (string, error) {
		if file == "nvim" {
			return "/usr/bin/nvim", nil
		}
		return "", errors.New("not found")
	}
	os.Exit(m.Run())
}
