package worktree

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// testRepo makes a git repo in a temp dir that ignores the user's git config.
func testRepo(t *testing.T) (dir string, git func(args ...string)) {
	t.Helper()
	dir = t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(t.TempDir(), "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git = func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	git("config", "user.name", "Example")
	git("config", "user.email", "example@example.com")
	return dir, git
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDiffIsTheSameWhateverTheGitConfig(t *testing.T) {
	dir, git := testRepo(t)
	write(t, dir, "a.go", "one\ntwo\n")
	write(t, dir, "café.txt", "x\n")
	write(t, dir, "gone.txt", "x\n-- y\n")
	write(t, dir, "old.txt", "1\n2\n3\n4\n5\n6\n")
	write(t, dir, "img.bin", "\x00\x01")
	git("add", "-A")
	git("commit", "-qm", "first")

	write(t, dir, "a.go", "one\ndiff --git a/fake b/fake\n++ x\n")
	write(t, dir, "café.txt", "x\ny\n")
	write(t, dir, "img.bin", "\x00\x02")
	git("rm", "-q", "gone.txt")
	git("mv", "old.txt", "new.txt")
	write(t, dir, "naïve.txt", "n\n") // untracked

	want := []DiffFile{
		{Name: "a.go", Status: "M", Added: 2, Removed: 1},
		{Name: "café.txt", Status: "M", Added: 1},
		{Name: "gone.txt", Status: "D", Removed: 2},
		{Name: "img.bin", Status: "M", IsBinary: true},
		{Name: "new.txt", OldName: "old.txt", Status: "R"},
		{Name: "naïve.txt", Status: "?", Added: 1},
	}
	for _, cfg := range []string{
		"", "diff.mnemonicPrefix=true", "diff.noprefix=true", "color.ui=always", "color.diff=always", "diff.external=false",
	} {
		if cfg != "" {
			t.Setenv("GIT_CONFIG_PARAMETERS", "'"+cfg+"'")
		}
		res, err := DiffParsed(dir)
		if err != nil {
			t.Fatalf("%s: %v", cfg, err)
		}
		got := res.Files
		for i := range got {
			if got[i].Patch == "" {
				t.Errorf("%s: %s has no patch", cfg, got[i].Name)
			}
			got[i].Patch = ""
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("config %q:\n got %+v\nwant %+v", cfg, got, want)
		}
	}
}
