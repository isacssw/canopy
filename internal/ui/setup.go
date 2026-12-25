package ui

import (
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/isacssw/canopy/internal/cmdline"
	"github.com/isacssw/canopy/internal/config"
)

// The setup wizard is one screen: which agent command to run. Everything else
// has a default and can be changed later (t for the theme, the config file for
// the rest).

type pathCheckMsg struct {
	command string
	found   bool
}

type configSavedMsg struct {
	cfg *config.Config
	err error
}

// Seams for tests: the wizard writes the user's config and looks at PATH.
var (
	saveSetupConfig = config.Save
	setupLookPath   = exec.LookPath
)

// knownAgents are offered as the default, first one installed wins.
var knownAgents = []string{"claude", "codex", "aider", "gemini"}

func defaultAgentCommand() string {
	for _, a := range knownAgents {
		if _, err := setupLookPath(a); err == nil {
			return a
		}
	}
	return knownAgents[0]
}

type SetupModel struct {
	width, height  int
	input          textinput.Model
	checked, found bool
	lastChecked    string
	saveErr        string
	result         *config.Config
	st             styles
	theme          Theme
}

func NewSetupModel() *SetupModel {
	ti := textinput.New()
	ti.SetValue(defaultAgentCommand())
	ti.Prompt = ""
	ti.CharLimit = 80
	ti.Cursor.SetMode(cursor.CursorStatic)
	m := &SetupModel{input: ti, theme: builtinThemes[0]}
	m.st = newStyles(m.theme)
	m.input.TextStyle = m.st.fg
	m.input.Cursor.Style = m.st.accent
	m.input.CursorEnd()
	return m
}

// Result returns the saved config, or nil if the user cancelled.
func (m *SetupModel) Result() *config.Config { return m.result }

func (m *SetupModel) Init() tea.Cmd {
	m.lastChecked = m.input.Value()
	return tea.Batch(m.input.Focus(), m.checkPathCmd(m.input.Value()))
}

func (m *SetupModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case pathCheckMsg:
		if msg.command == m.input.Value() {
			m.checked, m.found = true, msg.found
		}
		return m, nil
	case configSavedMsg:
		if msg.err != nil {
			m.saveErr = "couldn't save: " + msg.err.Error()
			return m, nil
		}
		m.result = msg.cfg
		return m, tea.Quit
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "enter":
			cmd := strings.TrimSpace(m.input.Value())
			if cmd == "" {
				cmd = defaultAgentCommand()
			}
			return m, m.saveConfigCmd(cmd)
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if v := m.input.Value(); v != m.lastChecked {
		m.lastChecked, m.checked = v, false
		return m, tea.Batch(cmd, m.checkPathCmd(v))
	}
	return m, cmd
}

func (m *SetupModel) checkPathCmd(command string) tea.Cmd {
	return func() tea.Msg {
		exe := cmdline.Executable(command)
		if exe == "" {
			return pathCheckMsg{command: command}
		}
		_, err := setupLookPath(exe)
		return pathCheckMsg{command: command, found: err == nil}
	}
}

func (m *SetupModel) saveConfigCmd(agentCmd string) tea.Cmd {
	name := cmdline.Executable(agentCmd)
	if name == "" {
		name = agentCmd
	}
	return func() tea.Msg {
		cfg := &config.Config{Agents: []config.AgentProfile{{Name: name, Command: agentCmd}}}
		if err := saveSetupConfig(cfg); err != nil {
			return configSavedMsg{err: err}
		}
		return configSavedMsg{cfg: cfg}
	}
}

func (m *SetupModel) View() string {
	if m.width == 0 {
		return ""
	}
	w := max(30, min(56, m.width-8))
	m.input.Width = w - 4

	logo := m.st.brand.Render(logoASCII)
	if w < lipgloss.Width(logoASCII) || m.height < 22 {
		logo = m.st.brand.Render("canopy")
	}
	status := ""
	switch {
	case m.saveErr != "":
		status = m.st.errorS.Render(m.saveErr)
	case m.checked && m.found:
		status = m.st.success.Render("✓ on PATH")
	case m.checked:
		status = m.st.warn.Render("not on PATH")
	}
	lines := []string{
		logo,
		"",
		m.st.muted.Render(Tagline),
		"",
		"",
		m.st.fg.Render("Agent command"),
		m.st.accent.Render("› ") + m.input.View(),
		status,
		"",
		m.st.key("⏎") + " " + m.st.muted.Render("start") + "   " + m.st.key("esc") + " " + m.st.muted.Render("quit"),
	}
	joined := lipgloss.JoinVertical(lipgloss.Left, lines...)
	body := fitBlock(joined, max(w, lipgloss.Width(logo)), lipgloss.Height(joined))
	frame := fitBlock(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, body), m.width, m.height)
	if m.st.plain {
		return frame
	}
	return newPainter(m.theme).paint(frame)
}
