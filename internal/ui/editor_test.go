package ui

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/isacssw/canopy/internal/config"
)

// fakeEditorEnv sets $VISUAL/$EDITOR and which executables exist for one test.
func fakeEditorEnv(t *testing.T, env map[string]string, installed ...string) {
	t.Helper()
	origGet, origLook := editorGetenv, editorLookPath
	editorGetenv = func(k string) string { return env[k] }
	editorLookPath = func(file string) (string, error) {
		for _, i := range installed {
			if i == file {
				return "/usr/bin/" + file, nil
			}
		}
		return "", errors.New("not found")
	}
	t.Cleanup(func() { editorGetenv, editorLookPath = origGet, origLook })
}

func TestResolveEditorOrder(t *testing.T) {
	cases := []struct {
		name      string
		cfg       *config.Config
		env       map[string]string
		installed []string
		want      editorChoice
	}{
		{"config wins", &config.Config{Editor: "hx"}, map[string]string{"VISUAL": "code", "EDITOR": "vim"}, []string{"hx", "code", "vim"}, editorChoice{"hx", "config"}},
		{"VISUAL before EDITOR", nil, map[string]string{"VISUAL": "nvim -u NONE", "EDITOR": "vim"}, []string{"nvim", "vim"}, editorChoice{"nvim -u NONE", "$VISUAL"}},
		{"EDITOR", nil, map[string]string{"EDITOR": "vim"}, []string{"vim"}, editorChoice{"vim", "$EDITOR"}},
		{"nvim default", nil, nil, []string{"nvim", "vi"}, editorChoice{"nvim", "default"}},
		{"vi last", nil, nil, []string{"vi"}, editorChoice{"vi", "default"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fakeEditorEnv(t, tc.env, tc.installed...)
			got, err := resolveEditor(tc.cfg)
			if err != nil {
				t.Fatalf("resolveEditor() error = %v", err)
			}
			if got != tc.want {
				t.Fatalf("resolveEditor() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestResolveEditorMissingSaysHowToFix(t *testing.T) {
	fakeEditorEnv(t, map[string]string{"EDITOR": "subl"})
	_, err := resolveEditor(nil)
	if err == nil || !strings.Contains(err.Error(), `"subl" not found`) || !strings.Contains(err.Error(), `set "editor"`) {
		t.Fatalf("resolveEditor() error = %v, want an actionable message naming subl", err)
	}
	fakeEditorEnv(t, nil)
	if _, err := resolveEditor(nil); err == nil || !strings.Contains(err.Error(), "no editor found") {
		t.Fatalf("resolveEditor() error = %v, want no editor found", err)
	}
}

func TestBuildEditorCommand(t *testing.T) {
	file := `/tmp/my wt/a "b".go`
	cases := []struct {
		editor   string
		target   editorTarget
		wantArgs []string
		wantBg   bool
	}{
		{"nvim", editorTarget{Dir: "/tmp/my wt", File: file, Line: 42}, []string{"nvim", "+42", file}, false},
		{"vim -u NORC", editorTarget{Dir: "/tmp/my wt", File: "/tmp/my wt/main.go", Line: 12}, []string{"vim", "-u", "NORC", "+12", "/tmp/my wt/main.go"}, false},
		{"nvim", editorTarget{Dir: "/tmp/my wt"}, []string{"nvim", "/tmp/my wt"}, false},
		{"code --profile work", editorTarget{Dir: "/tmp/my wt", File: file, Line: 42}, []string{"code", "--profile", "work", "--reuse-window", "--goto", file + ":42:1"}, true},
		{"cursor", editorTarget{Dir: "/tmp/my wt"}, []string{"cursor", "/tmp/my wt"}, true},
		{"zed", editorTarget{Dir: "/tmp/my wt", File: "/tmp/my wt/main.go", Line: 7}, []string{"zed", "/tmp/my wt/main.go:7"}, true},
		{"hx", editorTarget{Dir: "/tmp/my wt", File: "/tmp/my wt/main.go", Line: 7}, []string{"hx", "/tmp/my wt/main.go:7"}, false},
	}
	for _, tc := range cases {
		cmd, bg, err := buildEditorCommand(editorChoice{Command: tc.editor}, tc.target)
		if err != nil {
			t.Fatalf("%s: error = %v", tc.editor, err)
		}
		if !reflect.DeepEqual(cmd.Args, tc.wantArgs) || bg != tc.wantBg {
			t.Errorf("%s: args = %q bg = %v, want %q bg = %v", tc.editor, cmd.Args, bg, tc.wantArgs, tc.wantBg)
		}
		if cmd.Dir != tc.target.Dir {
			t.Errorf("%s: dir = %q, want %q", tc.editor, cmd.Dir, tc.target.Dir)
		}
	}
}

func TestBuildNvimRemoteOpenCommand(t *testing.T) {
	got := buildNvimRemoteOpenCommand("/tmp/my wt", `/tmp/my wt/a "b".go`, 42)
	want := `<C-\><C-N>:if winnr('$') > 1 | close | endif | execute 'tcd ' . fnameescape("/tmp/my wt") | execute 'edit +42 ' . fnameescape("/tmp/my wt/a \"b\".go")<CR>`
	if got != want {
		t.Fatalf("buildNvimRemoteOpenCommand() mismatch\n got: %q\nwant: %q", got, want)
	}
	if got := buildNvimRemoteOpenCommand("/tmp/wt", "", 0); !strings.Contains(got, `| execute 'edit ' . fnameescape("/tmp/wt")<CR>`) {
		t.Fatalf("opening a worktree should edit the directory, got %q", got)
	}
}

func TestBuildTmuxEditorArgs(t *testing.T) {
	argv := []string{"nvim", "+3", "/tmp/wt/a.go"}
	if got, want := buildTmuxEditorArgs(config.EditorModeTmuxWindow, "/tmp/wt", "nvim:a.go", argv),
		[]string{"new-window", "-c", "/tmp/wt", "-n", "nvim:a.go", "nvim", "+3", "/tmp/wt/a.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tmux-window args = %q, want %q", got, want)
	}
	if got, want := buildTmuxEditorArgs(config.EditorModeTmuxSplit, "/tmp/wt", "x", argv),
		[]string{"split-window", "-h", "-c", "/tmp/wt", "nvim", "+3", "/tmp/wt/a.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tmux-split args = %q, want %q", got, want)
	}
}

func TestFirstChangedLine(t *testing.T) {
	if got := firstChangedLine("diff --git a/x b/x\n@@ -10,2 +14,3 @@\n+a"); got != 14 {
		t.Fatalf("firstChangedLine() = %d, want 14", got)
	}
	if got := firstChangedLine("@@ -1,3 +1,7 @@\n package http\n \n-func Get() {}\n+import \"time\""); got != 3 {
		t.Fatalf("firstChangedLine() = %d, want 3 (skip the hunk's context)", got)
	}
	if got := firstChangedLine(""); got != 1 {
		t.Fatalf("firstChangedLine(empty) = %d, want 1", got)
	}
}

func TestEditorReturnKeepsStateAndReportsErrors(t *testing.T) {
	m := newTestModel(100, 30)
	m.mode = modeNormal
	m.mode = modeDiff
	_, cmd := m.Update(editorDoneMsg{name: "nvim"})
	if cmd == nil || m.mode != modeDiff {
		t.Fatalf("coming back from the editor should keep the view (mode %v) and reload", m.mode)
	}
	m.mode = modeNormal
	_, _ = m.Update(editorDoneMsg{name: "nvim", err: errors.New("exit status 1")})
	if !strings.Contains(m.renderFooter(), "nvim: exit status 1") {
		t.Fatalf("footer = %q, want the editor error", m.renderFooter())
	}
}
