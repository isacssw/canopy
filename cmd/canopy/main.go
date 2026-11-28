package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/config"
	"github.com/isacssw/canopy/internal/status"
	"github.com/isacssw/canopy/internal/ui"
	"github.com/isacssw/canopy/internal/worktree"
)

var version = "dev"

func versionString() string {
	v := version
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 7 {
				v += " (" + s.Value[:7] + ")"
				break
			}
		}
	}
	return v
}

func main() {
	if len(os.Args) == 2 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println(versionString())
		return
	}

	if len(os.Args) >= 2 && os.Args[1] == "status" {
		runStatus()
		return
	}

	if len(os.Args) == 2 && (os.Args[1] == "--help" || os.Args[1] == "-h") {
		fmt.Print(helpText())
		return
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading config: %v\n", err)
		os.Exit(1)
	}

	if cfg == nil {
		cfg, err = runSetup()
		if err != nil {
			fmt.Fprintf(os.Stderr, "setup failed: %v\n", err)
			os.Exit(1)
		}
	}

	if err := agent.CheckTmux(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	// Always re-detect repo root from cwd (allows running from any worktree).
	root, err := config.DetectRepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "not in a git repo: %v\n", err)
		os.Exit(1)
	}
	cfg.RepoRoot = root

	if wt, ok := nestedAgentSession(root); ok {
		branch := wt.Branch
		if branch == "" {
			branch = wt.Path
		}
		fmt.Fprintf(os.Stderr, "error: canopy is running inside the agent tmux session for %q; detach first or start canopy from another terminal\n", branch)
		os.Exit(1)
	}

	model := ui.New(cfg)

	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	model.SetProgram(p)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func helpText() string {
	var b strings.Builder
	b.WriteString("canopy - run and watch AI coding agents (Claude Code, Codex, others) across git worktrees\n\n")
	b.WriteString("Usage: canopy [--version] [--help] [status]\n\n")
	b.WriteString("Subcommands:\n  status     output worktree and agent status as JSON\n\n")
	b.WriteString("Keys (press ? in Canopy for the guide, ctrl+p for every command):\n")
	b.WriteString(ui.HelpText())
	b.WriteString("\nThemes: " + strings.Join(ui.ThemeNames(), ", ") + " (set \"theme\" in the config or press t)\n")
	b.WriteString("Editor: \"editor\" in the config, then $VISUAL, $EDITOR, nvim, vi\n")
	b.WriteString("Config: ~/.config/canopy/config.json\n")
	return b.String()
}

func runStatus() {
	if err := agent.CheckTmux(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	root, err := config.DetectRepoRoot()
	if err != nil {
		fmt.Fprintf(os.Stderr, "not in a git repo: %v\n", err)
		os.Exit(1)
	}

	cfg := &config.Config{RepoRoot: root}
	if err := status.Run(os.Stdout, cfg); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func runSetup() (*config.Config, error) {
	m := ui.NewSetupModel()
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return nil, err
	}
	cfg := m.Result()
	if cfg == nil {
		return nil, fmt.Errorf("setup cancelled")
	}
	return cfg, nil
}

func nestedAgentSession(repoRoot string) (worktree.Worktree, bool) {
	current := agent.CurrentTmuxSessionName()
	if current == "" {
		return worktree.Worktree{}, false
	}

	wts, err := worktree.List(repoRoot)
	if err != nil {
		return worktree.Worktree{}, false
	}

	return matchingWorktreeForSession(repoRoot, current, wts)
}

func matchingWorktreeForSession(repoRoot, sessionName string, wts []worktree.Worktree) (worktree.Worktree, bool) {
	for _, wt := range wts {
		if agent.SessionNameFor(repoRoot, wt.Branch, wt.Path) == sessionName {
			return wt, true
		}
	}

	return worktree.Worktree{}, false
}
