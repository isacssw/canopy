package worktree

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

type Worktree struct {
	Path       string
	Branch     string
	BaseBranch string // detected from branch name convention (e.g. feat/x → main)
	IsMain     bool
}

// List returns all git worktrees for the given repo root.
func List(repoRoot string) ([]Worktree, error) {
	out, err := gitOutput(repoRoot, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, fmt.Errorf("git worktree list: %w", err)
	}
	return parse(string(out), repoRoot), nil
}

// Each calls f for every worktree, up to 8 at a time, and waits for all of them.
// Looking up a worktree's agent runs a tmux process, so one by one adds up.
func Each(wts []Worktree, f func(i int, wt Worktree)) {
	slots := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i, wt := range wts {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			f(i, wt)
		}()
	}
	wg.Wait()
}

func parse(raw, repoRoot string) []Worktree {
	var result []Worktree
	blocks := strings.Split(strings.TrimSpace(raw), "\n\n")
	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		wt := Worktree{}
		for _, line := range lines {
			if strings.HasPrefix(line, "worktree ") {
				wt.Path = strings.TrimPrefix(line, "worktree ")
			} else if strings.HasPrefix(line, "branch ") {
				ref := strings.TrimPrefix(line, "branch ")
				// refs/heads/feat/my-feature → feat/my-feature
				wt.Branch = strings.TrimPrefix(ref, "refs/heads/")
			}
		}
		if wt.Path != "" {
			wt.BaseBranch = detectBase(wt.Branch)
			result = append(result, wt)
		}
	}

	// Prefer an explicit path match. If repoRoot is not canonical (or missing),
	// fall back to the first git worktree entry, which is the main worktree.
	mainIdx := -1
	cleanRoot := filepath.Clean(repoRoot)
	for i := range result {
		if filepath.Clean(result[i].Path) == cleanRoot {
			mainIdx = i
			break
		}
	}
	if mainIdx == -1 && len(result) > 0 {
		mainIdx = 0
	}
	if mainIdx >= 0 {
		result[mainIdx].IsMain = true
	}

	return result
}

// detectBase infers the base branch from naming conventions.
// feat/foo, fix/foo, chore/foo → main
// release/x → main
// hotfix/x → main
func detectBase(branch string) string {
	prefixes := []string{"feat/", "fix/", "chore/", "release/", "hotfix/", "refactor/", "test/"}
	for _, p := range prefixes {
		if strings.HasPrefix(branch, p) {
			return "main"
		}
	}
	return ""
}

// Create creates a new git worktree with a new branch.
func Create(repoRoot, path, branch, baseBranch string) error {
	out, err := gitCombinedOutput(repoRoot, "worktree", "add", "-b", branch, path, baseBranch)
	if err != nil {
		return fmt.Errorf("git worktree add: %w\n%s", err, string(out))
	}
	return nil
}

// Delete removes a git worktree and its branch.
func Delete(repoRoot, path, branch string) error {
	out, err := gitCombinedOutput(repoRoot, "worktree", "remove", "--force", path)
	if err != nil {
		return fmt.Errorf("git worktree remove: %w\n%s", err, string(out))
	}
	if branch != "" {
		delOut, delErr := gitCombinedOutput(repoRoot, "branch", "-D", branch)
		if delErr != nil {
			return fmt.Errorf("worktree removed but failed to delete branch %q: %w\n%s", branch, delErr, strings.TrimSpace(string(delOut)))
		}
	}
	return nil
}

// DiffFile holds per-file diff information.
type DiffFile struct {
	Name     string // e.g. "internal/ui/model.go"
	OldName  string // non-empty for renames
	Status   string // "M", "A", "D", "R", "?"
	Added    int
	Removed  int
	IsBinary bool
	Patch    string // raw diff chunk for this file
}

// DiffResult holds the parsed diff for all changed files.
type DiffResult struct {
	Files []DiffFile
}

// diffArgs are the git arguments for a worktree's uncommitted changes. The
// flags pin the format parsePatch reads, whatever the user's git config says
// (diff.mnemonicPrefix, diff.noprefix, color.ui, diff.external, core.quotePath).
var diffArgs = []string{
	"-c", "core.quotePath=false", "diff", "HEAD",
	"--no-color", "--no-ext-diff", "--submodule=short", "--src-prefix=a/", "--dst-prefix=b/",
}

// DiffParsed returns structured per-file diff data.
func DiffParsed(path string) (DiffResult, error) {
	// The two git reads don't depend on each other, so they run side by side.
	untrackedOut := make(chan []byte, 1)
	go func() {
		out, _ := gitOutput(path, "ls-files", "-z", "--others", "--exclude-standard")
		untrackedOut <- out // nil on error: the diff still shows tracked changes
	}()

	patch, err := gitOutput(path, diffArgs...)
	if err != nil {
		return DiffResult{}, fmt.Errorf("git diff: %w", err)
	}
	result := DiffResult{Files: parsePatch(string(patch))}

	// Include untracked files
	for _, name := range strings.Split(string(<-untrackedOut), "\x00") {
		if name == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(path, name))
		if err != nil {
			continue
		}
		df := DiffFile{Name: name, Status: "?"}
		if bytes.ContainsRune(data, 0) {
			df.IsBinary = true
			df.Patch = fmt.Sprintf("diff --git a/%s b/%s\nnew file\nBinary file %s", name, name, name)
		} else {
			content := string(data)
			lines := strings.Split(content, "\n")
			if len(lines) > 0 && lines[len(lines)-1] == "" {
				lines = lines[:len(lines)-1]
			}
			df.Added = len(lines)
			df.Patch = buildNewFilePatch(name, lines)
		}
		result.Files = append(result.Files, df)
	}

	return result, nil
}

// buildNewFilePatch creates a synthetic diff patch for an untracked file.
func buildNewFilePatch(name string, lines []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\n", name, name)
	b.WriteString("new file\n")
	b.WriteString("--- /dev/null\n")
	fmt.Fprintf(&b, "+++ b/%s\n", name)
	fmt.Fprintf(&b, "@@ -0,0 +1,%d @@\n", len(lines))
	for _, l := range lines {
		b.WriteByte('+')
		b.WriteString(l)
		b.WriteByte('\n')
	}
	return b.String()
}

// parsePatch splits a full git diff into files. Lines inside a hunk start with
// a space, +, - or \, so only a real header starts a line with the marker.
func parsePatch(patch string) []DiffFile {
	const marker = "diff --git "
	var files []DiffFile
	for strings.HasPrefix(patch, marker) {
		chunk, rest := patch, ""
		if next := strings.Index(patch, "\n"+marker); next >= 0 {
			chunk, rest = patch[:next+1], patch[next+1:]
		}
		files = append(files, parsePatchChunk(chunk))
		patch = rest
	}
	return files
}

// parsePatchChunk extracts file metadata from a single diff chunk.
func parsePatchChunk(chunk string) DiffFile {
	df := DiffFile{Patch: chunk, Status: "M"}
	inHunk := false
	for line := range strings.Lines(chunk) {
		if inHunk {
			switch line[0] {
			case '+':
				df.Added++
			case '-':
				df.Removed++
			}
			continue
		}
		line = strings.TrimSuffix(line, "\n")
		if strings.HasPrefix(line, "diff --git a/") {
			parts := strings.SplitN(line, " b/", 2)
			if len(parts) == 2 {
				df.Name = parts[1]
			}
		} else if strings.HasPrefix(line, "new file mode") {
			df.Status = "A"
		} else if strings.HasPrefix(line, "deleted file mode") {
			df.Status = "D"
		} else if strings.HasPrefix(line, "rename from ") {
			df.OldName = strings.TrimPrefix(line, "rename from ")
			df.Status = "R"
		} else if strings.HasPrefix(line, "rename to ") {
			df.Name = strings.TrimPrefix(line, "rename to ")
		} else if strings.HasPrefix(line, "Binary files") {
			df.IsBinary = true
		} else if strings.HasPrefix(line, "@@") {
			inHunk = true
		}
	}
	return df
}

func gitOutput(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	return cmd.Output()
}

func gitCombinedOutput(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	return cmd.CombinedOutput()
}
