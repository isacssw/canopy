package ui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/isacssw/canopy/internal/cmdline"
	"github.com/isacssw/canopy/internal/config"
)

// editorChoice is the editor Canopy will run and where the choice came from,
// so messages can say "nvim (from $EDITOR)".
type editorChoice struct {
	Command string // full command line, possibly with flags
	Source  string // "config", "$VISUAL", "$EDITOR" or "default"
}

// Name is the editor's executable name, for messages.
func (e editorChoice) Name() string {
	return filepath.Base(cmdline.Executable(e.Command))
}

// Seams for tests.
var (
	editorGetenv   = os.Getenv
	editorLookPath = exec.LookPath
)

// errNoEditor says how to fix a missing editor rather than echoing exec's error.
type errNoEditor struct{ tried string }

func (e errNoEditor) Error() string {
	if e.tried != "" {
		return fmt.Sprintf("editor %q not found on PATH; set \"editor\" in %s or $EDITOR", e.tried, displayPath(config.DefaultConfigPath()))
	}
	return fmt.Sprintf("no editor found; set \"editor\" in %s or $EDITOR", displayPath(config.DefaultConfigPath()))
}

// displayPath shortens the home directory to ~ for messages.
func displayPath(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" || !strings.HasPrefix(p, home+string(filepath.Separator)) {
		return p
	}
	return "~" + p[len(home):]
}

// resolveEditor picks the editor: the config's "editor", then $VISUAL, then
// $EDITOR, then nvim, then vi. A named editor that isn't installed is an error
// (we don't silently open a different one).
func resolveEditor(cfg *config.Config) (editorChoice, error) {
	candidates := []editorChoice{}
	if cfg != nil && strings.TrimSpace(cfg.Editor) != "" {
		candidates = append(candidates, editorChoice{cfg.Editor, "config"})
	}
	if v := strings.TrimSpace(editorGetenv("VISUAL")); v != "" {
		candidates = append(candidates, editorChoice{v, "$VISUAL"})
	}
	if v := strings.TrimSpace(editorGetenv("EDITOR")); v != "" {
		candidates = append(candidates, editorChoice{v, "$EDITOR"})
	}
	if len(candidates) > 0 {
		c := candidates[0]
		if _, err := editorLookPath(cmdline.Executable(c.Command)); err != nil {
			return editorChoice{}, errNoEditor{tried: cmdline.Executable(c.Command)}
		}
		return c, nil
	}
	for _, fallback := range []string{"nvim", "vi"} {
		if _, err := editorLookPath(fallback); err == nil {
			return editorChoice{fallback, "default"}, nil
		}
	}
	return editorChoice{}, errNoEditor{}
}

// editorKind groups editors by how they take a file and line.
type editorKind int

const (
	editorTerminal editorKind = iota // vim, nvim, nano, hx, micro, kak, emacs -nw: +LINE FILE
	editorVSCode                     // code, cursor, codium...: --goto FILE:LINE, runs in the background
	editorGUI                        // other GUI editors (subl, zed, mate): FILE:LINE, background
	editorColon                      // terminal editors that take FILE:LINE (helix, micro)
)

func classifyEditor(exe string) editorKind {
	switch strings.ToLower(filepath.Base(exe)) {
	case "code", "code-insiders", "codium", "cursor", "windsurf":
		return editorVSCode
	case "subl", "zed", "mate", "gedit", "kate", "gvim", "mvim", "neovide":
		return editorGUI
	case "hx", "helix", "micro":
		return editorColon
	default:
		return editorTerminal
	}
}

// editorTarget is what to open: a directory, or a file at a line.
type editorTarget struct {
	Dir  string // worktree; the editor's working directory
	File string // optional; absolute path
	Line int    // optional; 1-based
}

// buildEditorCommand returns the command for choice and target, and whether it
// runs in the background (GUI editors) instead of taking over the terminal.
func buildEditorCommand(choice editorChoice, t editorTarget) (*exec.Cmd, bool, error) {
	fields := cmdline.Fields(choice.Command)
	if len(fields) == 0 {
		return nil, false, errNoEditor{}
	}
	exe, args := fields[0], append([]string{}, fields[1:]...)
	kind := classifyEditor(exe)
	switch {
	case t.File == "":
		args = append(args, t.Dir)
	case kind == editorVSCode:
		args = append(args, "--reuse-window", "--goto", fmt.Sprintf("%s:%d:1", t.File, max(t.Line, 1)))
	case kind == editorGUI || kind == editorColon:
		args = append(args, fmt.Sprintf("%s:%d", t.File, max(t.Line, 1)))
	default:
		if t.Line > 0 {
			args = append(args, fmt.Sprintf("+%d", t.Line))
		}
		args = append(args, t.File)
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = t.Dir
	return cmd, kind == editorVSCode || kind == editorGUI, nil
}

// buildNvimRemoteOpenCommand is sent to a parent Neovim ($NVIM) when Canopy
// runs in a Neovim terminal: leave terminal mode, close Canopy's window if it
// isn't the only one (the canopy.nvim float), set the tab's directory to the
// worktree and open the file at the line (or the worktree itself).
func buildNvimRemoteOpenCommand(wtPath, filePath string, line int) string {
	open := fmt.Sprintf("execute 'edit ' . fnameescape(%q)", wtPath)
	if filePath != "" {
		open = fmt.Sprintf("execute 'edit +%d ' . fnameescape(%q)", max(line, 1), filePath)
	}
	return fmt.Sprintf(
		"<C-\\><C-N>:if winnr('$') > 1 | close | endif | execute 'tcd ' . fnameescape(%q) | %s<CR>",
		wtPath,
		open,
	)
}

// buildTmuxEditorArgs returns the tmux arguments that open argv in a new
// window or a split beside Canopy, in dir.
func buildTmuxEditorArgs(mode, dir, title string, argv []string) []string {
	var args []string
	if mode == config.EditorModeTmuxSplit {
		args = []string{"split-window", "-h", "-c", dir}
	} else {
		args = []string{"new-window", "-c", dir, "-n", title}
	}
	return append(args, argv...)
}
