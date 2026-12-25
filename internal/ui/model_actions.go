package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/config"
	"github.com/isacssw/canopy/internal/worktree"
)

func (m *Model) refreshWorktrees() tea.Cmd {
	return m.refreshWorktreesThen("", "")
}

// refreshThenStart reloads the list, selects selPath and starts its agent.
func (m *Model) refreshThenStart(done, selPath string) tea.Cmd {
	refresh := m.refreshWorktreesThen(done, selPath)
	return func() tea.Msg {
		msg := refresh()
		if r, ok := msg.(worktreesRefreshedMsg); ok {
			r.start = true
			return r
		}
		return msg
	}
}

// refreshWorktreesThen reloads the list, then selects selPath (if set) and
// shows done (if set) as a success message.
func (m *Model) refreshWorktreesThen(done, selPath string) tea.Cmd {
	// Snapshot state on the UI goroutine; the command runs elsewhere.
	type entryState struct {
		agent      *agent.Agent
		unread     bool
		prevStatus agent.Status
	}
	stateMap := map[string]entryState{}
	for _, e := range m.entries {
		stateMap[e.wt.Path] = entryState{e.agent, e.unread, e.prevStatus}
	}
	cfg := m.cfg
	return func() tea.Msg {
		wts, err := worktree.List(cfg.RepoRoot)
		if err != nil {
			return errMsg{err}
		}
		entries := make([]entry, 0, len(wts))
		for _, wt := range wts {
			st, ok := stateMap[wt.Path]
			if !ok {
				a := agent.New()
				a.Reconnect(wt.Path, wt.Branch, cfg.RepoRoot, cfg.TmuxPrefix)
				a.SetIdleTimeout(cfg.IdleTimeoutSecs)
				st = entryState{agent: a, prevStatus: a.Status()}
			}
			entries = append(entries, entry{wt: wt, agent: st.agent, unread: st.unread, prevStatus: st.prevStatus})
		}
		return worktreesRefreshedMsg{entries: entries, done: done, selPath: selPath}
	}
}

func (m *Model) runAgentWithProfile(profile config.AgentProfile) tea.Cmd {
	e := m.selected()
	if e == nil {
		return nil
	}
	wtPath := e.wt.Path
	if isActive(e.agent.Status()) {
		return m.notify(toastInfo, "already running")
	}

	e.agent.Reset()
	m.bindAgentOnChange(wtPath, e.agent)
	if err := e.agent.Start(e.wt.Path, profile.Command, e.wt.Branch, m.cfg.RepoRoot, m.cfg.TmuxPrefix); err != nil {
		return m.notify(toastError, "couldn't start "+profile.Name+": "+err.Error())
	}
	e.prevStatus = agent.StatusRunning
	return tea.Batch(
		m.notify(toastSuccess, "started "+profile.Name),
		func() tea.Msg { return agentChangedMsg{wtPath: wtPath} },
	)
}

func (m *Model) killAgent() tea.Cmd {
	e := m.selected()
	if e == nil {
		return nil
	}
	ag, wtPath := e.agent, e.wt.Path
	return tea.Batch(m.startBusy("stopping agent"), func() tea.Msg {
		ag.Kill()
		return killDoneMsg{wtPath: wtPath}
	})
}

func (m *Model) attachAgent() tea.Cmd {
	e := m.selected()
	if e == nil {
		return nil
	}
	name := e.agent.SessionName()
	if name == "" {
		return m.notify(toastInfo, "no agent")
	}
	cmd, err := buildTmuxAttachCommand(name)
	if err != nil {
		return m.notify(toastError, "couldn't attach: "+err.Error())
	}
	wtPath := e.wt.Path
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		if err != nil {
			return errMsg{fmt.Errorf("attach: %w", err)}
		}
		return agentChangedMsg{wtPath: wtPath}
	})
}

var currentTmuxSocketPath = func() (string, error) {
	out, err := exec.Command("tmux", "display-message", "-p", "#{socket_path}").Output()
	if err != nil {
		return "", fmt.Errorf("detect current tmux socket: %w", err)
	}

	socket := strings.TrimSpace(string(out))
	if socket == "" {
		return "", fmt.Errorf("detect current tmux socket: empty socket path")
	}

	return socket, nil
}

func buildTmuxAttachCommand(name string) (*exec.Cmd, error) {
	if os.Getenv("TMUX") == "" {
		return exec.Command("tmux", "attach-session", "-t", agent.SessionTarget(name)), nil
	}

	socket, err := currentTmuxSocketPath()
	if err != nil {
		return nil, err
	}

	cmd := exec.Command("tmux", "-S", socket, "attach-session", "-t", agent.SessionTarget(name))
	env := os.Environ()
	filtered := env[:0]
	for _, entry := range env {
		if strings.HasPrefix(entry, "TMUX=") {
			continue
		}
		filtered = append(filtered, entry)
	}
	cmd.Env = filtered

	return cmd, nil
}

// openDiff loads the selected worktree's diff; keepFile re-selects a file when
// reloading after the editor closes.
func (m *Model) openDiff(keepFile string) tea.Cmd {
	e := m.selected()
	if e == nil {
		return nil
	}
	wt := e.wt
	busy := m.startBusy("loading diff")
	return tea.Batch(busy, func() tea.Msg {
		result, err := worktree.DiffParsed(wt.Path)
		if err != nil {
			return errMsg{fmt.Errorf("diff: %w", err)}
		}
		return diffReadyMsg{path: wt.Path, result: result, branch: wt.Branch, keepFile: keepFile}
	})
}

func (m *Model) createWorktree(branch, base string) tea.Cmd {
	m.mode = modeNormal
	safe := strings.ReplaceAll(branch, "/", "-")
	path := filepath.Join(filepath.Dir(m.cfg.RepoRoot), safe)
	busy := m.startBusy(fmt.Sprintf("creating %s from %s", branch, base))
	repo := m.cfg.RepoRoot
	refresh := m.refreshThenStart("created "+branch, path)
	return tea.Batch(busy, func() tea.Msg {
		if err := worktree.Create(repo, path, branch, base); err != nil {
			return errMsg{err}
		}
		return refresh()
	})
}

var hunkHeaderRe = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)`)

// firstChangedLine is the new-file line of the first added or removed line
// in patch (skipping the hunk's leading context), or 1.
func firstChangedLine(patch string) int {
	line := 0
	inHunk := false
	for _, l := range strings.Split(patch, "\n") {
		if mm := hunkHeaderRe.FindStringSubmatch(l); len(mm) >= 2 {
			if inHunk {
				break
			}
			n, err := strconv.Atoi(mm[1])
			if err != nil {
				return 1
			}
			line, inHunk = n, true
			continue
		}
		if !inHunk {
			continue
		}
		switch {
		case strings.HasPrefix(l, "+"), strings.HasPrefix(l, "-"):
			return max(line, 1)
		case strings.HasPrefix(l, " "), l == "":
			line++
		}
	}
	return max(line, 1)
}

func (m *Model) openDiffFileInEditor() tea.Cmd {
	e := m.selected()
	if e == nil || len(m.diffFiles) == 0 {
		return nil
	}
	df := m.diffFiles[m.diffCursor]
	return m.openEditor(editorTarget{
		Dir:  e.wt.Path,
		File: filepath.Join(e.wt.Path, df.Name),
		Line: firstChangedLine(df.Patch),
	})
}

// openEditor hands the target to the user's editor. In a Neovim terminal it
// asks the parent Neovim to open it; GUI editors start in the background;
// terminal editors either open in a tmux window/split (editor_mode) or take
// over the terminal, and Canopy comes back exactly as it was when they exit.
func (m *Model) openEditor(t editorTarget) tea.Cmd {
	if sock := os.Getenv("NVIM"); sock != "" {
		remote := buildNvimRemoteOpenCommand(t.Dir, t.File, t.Line)
		return func() tea.Msg {
			if out, err := exec.Command("nvim", "--server", sock, "--remote-send", remote).CombinedOutput(); err != nil {
				return errMsg{fmt.Errorf("couldn't reach the parent Neovim: %s", strings.TrimSpace(string(out)+" "+err.Error()))}
			}
			return toastMsg{kind: toastSuccess, text: "sent to Neovim"}
		}
	}

	choice, err := resolveEditor(m.cfg)
	if err != nil {
		return m.notify(toastError, err.Error())
	}
	cmd, background, err := buildEditorCommand(choice, t)
	if err != nil {
		return m.notify(toastError, err.Error())
	}
	name := choice.Name()
	what := branchLabel(m.selected().wt)
	if t.File != "" {
		what = filepath.Base(t.File)
	}

	if background {
		return func() tea.Msg {
			if err := cmd.Start(); err != nil {
				return errMsg{fmt.Errorf("%s: %w", name, err)}
			}
			go func() { _ = cmd.Wait() }()
			return toastMsg{kind: toastSuccess, text: "opened in " + name}
		}
	}

	mode := ""
	if m.cfg != nil {
		mode = m.cfg.EditorMode
	}
	if mode == config.EditorModeTmuxWindow || mode == config.EditorModeTmuxSplit {
		if os.Getenv("TMUX") != "" {
			args := buildTmuxEditorArgs(mode, t.Dir, name+":"+what, cmd.Args)
			where := "a tmux window"
			if mode == config.EditorModeTmuxSplit {
				where = "a tmux split"
			}
			return func() tea.Msg {
				if err := agent.RunTmux(args...); err != nil {
					return errMsg{err}
				}
				return toastMsg{kind: toastSuccess, text: "opened in " + where}
			}
		}
		// Not inside tmux: fall through to suspending, which always works.
	}

	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return editorDoneMsg{name: name, err: err}
	})
}

func (m *Model) executePendingDelete() tea.Cmd {
	// Leave m.mode alone: the delete finishing must not close what you're doing.
	pd := m.pendingDelete
	m.pendingDelete = nil
	if pd == nil {
		return nil
	}
	repo := m.cfg.RepoRoot
	refresh := m.refreshWorktreesThen("deleted "+pd.branch, "")
	busy := m.startBusy("deleting " + pd.branch)
	return tea.Batch(busy, func() tea.Msg {
		pd.ag.Kill()
		if err := worktree.Delete(repo, pd.wtPath, pd.branch); err != nil {
			return errMsg{err}
		}
		return refresh()
	})
}
