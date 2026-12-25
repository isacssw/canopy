package status

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/config"
)

// The JSON is a public contract: canopy.nvim and scripts read it.
func TestRunPrintsEveryWorktreeInOrder(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir()) // git prints resolved paths
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(dir, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	repo := filepath.Join(dir, "project")
	for _, args := range [][]string{
		{"init", "-q", "-b", "main", repo},
		{"-C", repo, "-c", "user.name=Example", "-c", "user.email=example@example.com", "commit", "-q", "--allow-empty", "-m", "first"},
		{"-C", repo, "worktree", "add", "-q", "-b", "feat/a", filepath.Join(dir, "a")},
		{"-C", repo, "worktree", "add", "-q", "-b", "feat/b", filepath.Join(dir, "b")},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	// A stand-in tmux where only feat/b has a session, waiting on a question.
	session := agent.SessionNameFor(repo, "feat/b", "")
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\ncase \"$*\" in *=" + session + ":*) printf '0,,claude\\n? Do you want to proceed?\\n' ;; *) exit 1 ;; esac\n"
	if err := os.WriteFile(filepath.Join(bin, "tmux"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	var out bytes.Buffer
	if err := Run(&out, &config.Config{RepoRoot: repo}); err != nil {
		t.Fatal(err)
	}
	worktree := func(path, branch, isMain, base, status, active string) string {
		return `    {
      "path": "` + path + `",
      "branch": "` + branch + `",
      "is_main": ` + isMain + `,
      "base_branch": "` + base + `",
      "agent": {
        "session": "` + agent.SessionNameFor(repo, branch, "") + `",
        "status": "` + status + `",
        "active": ` + active + `
      }
    }`
	}
	want := `{
  "repo_root": "` + repo + `",
  "worktrees": [
` + strings.Join([]string{
		worktree(repo, "main", "true", "", "idle", "false"),
		worktree(filepath.Join(dir, "a"), "feat/a", "false", "main", "idle", "false"),
		worktree(filepath.Join(dir, "b"), "feat/b", "false", "main", "waiting", "true"),
	}, ",\n") + `
  ],
  "summary": {
    "total": 3,
    "running": 0,
    "waiting": 1,
    "done": 0,
    "error": 0,
    "idle": 2
  }
}
`
	if out.String() != want {
		t.Fatalf("canopy status printed\n%s\nwant\n%s", out.String(), want)
	}
}
