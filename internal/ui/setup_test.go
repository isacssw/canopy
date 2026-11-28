package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/isacssw/canopy/internal/config"
)

func TestSetupIsOneScreenAndSavesTheCommand(t *testing.T) {
	var saved *config.Config
	orig := saveSetupConfig
	saveSetupConfig = func(c *config.Config) error { saved = c; return nil }
	defer func() { saveSetupConfig = orig }()

	origLook := setupLookPath
	setupLookPath = func(string) (string, error) { return "", errors.New("not found") }
	defer func() { setupLookPath = origLook }()

	m := NewSetupModel()
	m.Init()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	v := ansi.Strip(m.View())
	for _, want := range []string{"Agent command", "claude", "start"} {
		if !strings.Contains(v, want) {
			t.Fatalf("setup screen missing %q:\n%s", want, v)
		}
	}
	for range "claude" {
		m.Update(tea.KeyMsg{Type: tea.KeyBackspace})
	}
	for _, r := range "codex --full-auto" {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m.Update(cmd())
	if saved == nil || saved.Agents[0].Command != "codex --full-auto" || saved.Agents[0].Name != "codex" {
		t.Fatalf("saved config = %+v", saved)
	}
	if m.Result() == nil {
		t.Fatal("Result() should return the saved config")
	}
}

func TestSetupDefaultsToAnInstalledAgent(t *testing.T) {
	orig := setupLookPath
	setupLookPath = func(f string) (string, error) {
		if f == "codex" {
			return "/usr/bin/codex", nil
		}
		return "", errors.New("not found")
	}
	defer func() { setupLookPath = orig }()
	if got := NewSetupModel().input.Value(); got != "codex" {
		t.Fatalf("default agent = %q, want codex (the first one installed)", got)
	}
}
