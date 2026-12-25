package config

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/isacssw/canopy/internal/cmdline"
)

type AgentProfile struct {
	Name    string `json:"name"`
	Command string `json:"command"`
}

type Config struct {
	AgentCommand    string         `json:"agent_command"`    // legacy, kept for compat
	Agents          []AgentProfile `json:"agents,omitempty"` // new
	RepoRoot        string         `json:"repo_root"`
	LeftPanelWidth  int            `json:"left_panel_width,omitempty"`  // 0 = fit the longest branch, 24–36
	Theme           string         `json:"theme,omitempty"`             // see `canopy --help`; "" = canopy
	OutputColors    string         `json:"output_colors,omitempty"`     // "", "preserve", "plain", "adaptive"
	IdleTimeoutSecs int            `json:"idle_timeout_secs,omitempty"` // 0 = disabled
	TmuxPrefix      string         `json:"tmux_prefix,omitempty"`       // custom prefix key for canopy tmux sessions (e.g. "C-Space")
	Editor          string         `json:"editor,omitempty"`            // editor command; overrides $VISUAL and $EDITOR
	EditorMode      string         `json:"editor_mode,omitempty"`       // "", "suspend", "tmux-window", "tmux-split"
	ReduceMotion    bool           `json:"reduce_motion,omitempty"`     // no spinners or cursor blink
	// TerminalBackground keeps the terminal's own background instead of the theme's.
	TerminalBackground bool `json:"terminal_background,omitempty"`
}

// Editor modes. EditorModeSuspend (the default) hands the terminal to the
// editor and restores Canopy when it exits; the tmux modes open the editor
// next to Canopy when Canopy runs inside tmux.
const (
	EditorModeSuspend    = "suspend"
	EditorModeTmuxWindow = "tmux-window"
	EditorModeTmuxSplit  = "tmux-split"
)

// ResolvedAgents returns the list of agent profiles to use.
// If the new Agents field is set it is returned as-is; otherwise the legacy
// AgentCommand field is wrapped in a single-element slice (defaulting to
// "claude" when both are empty).
func (c *Config) ResolvedAgents() []AgentProfile {
	if c == nil {
		return []AgentProfile{{Name: "claude", Command: "claude"}}
	}

	if agents := normalizeAgents(c.Agents); len(agents) > 0 {
		return agents
	}

	cmd := strings.TrimSpace(c.AgentCommand)
	if cmd == "" {
		cmd = "claude"
	}
	return []AgentProfile{{Name: defaultProfileName(cmd), Command: cmd}}
}

// Normalize applies non-destructive defaults and trims invalid values.
func (c *Config) Normalize() {
	if c == nil {
		return
	}

	c.AgentCommand = strings.TrimSpace(c.AgentCommand)
	c.Theme = strings.TrimSpace(c.Theme)
	c.OutputColors = strings.ToLower(strings.TrimSpace(c.OutputColors))
	switch c.OutputColors {
	case "", "preserve", "plain", "adaptive":
	default:
		c.OutputColors = ""
	}
	if c.LeftPanelWidth < 0 {
		c.LeftPanelWidth = 0
	}
	if c.IdleTimeoutSecs < 0 {
		c.IdleTimeoutSecs = 0
	}
	c.TmuxPrefix = strings.TrimSpace(c.TmuxPrefix)
	c.Editor = strings.TrimSpace(c.Editor)
	c.EditorMode = strings.ToLower(strings.TrimSpace(c.EditorMode))
	switch c.EditorMode {
	case EditorModeSuspend, EditorModeTmuxWindow, EditorModeTmuxSplit:
	default:
		c.EditorMode = ""
	}
	c.Agents = normalizeAgents(c.Agents)
}

func normalizeAgents(in []AgentProfile) []AgentProfile {
	if len(in) == 0 {
		return nil
	}

	agents := make([]AgentProfile, 0, len(in))
	for _, p := range in {
		cmd := strings.TrimSpace(p.Command)
		if cmd == "" {
			continue
		}
		name := strings.TrimSpace(p.Name)
		if name == "" {
			name = defaultProfileName(cmd)
		}
		agents = append(agents, AgentProfile{Name: name, Command: cmd})
	}
	return agents
}

func defaultProfileName(command string) string {
	name := cmdline.Executable(command)
	if name == "" {
		return command
	}
	return name
}

func DefaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "canopy", "config.json")
}

func Load() (*Config, error) {
	path := DefaultConfigPath()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // not yet configured
		}
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	cfg.Normalize()
	return &cfg, nil
}

func Save(cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("config is nil")
	}

	cfg.Normalize()

	path := DefaultConfigPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// Update loads the saved config, applies change and saves it, so a setting
// changed from inside the TUI (such as the theme) keeps everything else in the
// file as it was. It's an error when there is no saved config yet.
func Update(change func(*Config)) error {
	cfg, err := Load()
	if err != nil {
		return err
	}
	if cfg == nil {
		return fmt.Errorf("no config at %s", DefaultConfigPath())
	}
	change(cfg)
	return Save(cfg)
}

func DetectRepoRoot() (string, error) {
	// Prefer the main worktree path from porcelain output so the detected root
	// stays stable no matter which linked worktree canopy is launched from.
	if out, err := exec.Command("git", "worktree", "list", "--porcelain").Output(); err == nil {
		if root := detectMainWorktreePath(string(out)); root != "" {
			return root, nil
		}
	}

	// Fallback for older git versions or unusual repo layouts.
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("not inside a git repository")
	}
	return strings.TrimSpace(string(out)), nil
}

func detectMainWorktreePath(raw string) string {
	for _, line := range strings.Split(raw, "\n") {
		if !strings.HasPrefix(line, "worktree ") {
			continue
		}
		path := strings.TrimSpace(strings.TrimPrefix(line, "worktree "))
		if path == "" {
			continue
		}
		path = filepath.Clean(path)
		if !filepath.IsAbs(path) {
			if abs, err := filepath.Abs(path); err == nil {
				path = abs
			}
		}
		return path
	}
	return ""
}
