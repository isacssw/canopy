package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// colorDiffLine colours one line of a patch by what it does.
func colorDiffLine(line string, t Theme) string {
	style := lipgloss.NewStyle()
	switch {
	case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
		style = style.Foreground(t.Success)
	case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
		style = style.Foreground(t.Error)
	case strings.HasPrefix(line, "@@"):
		style = style.Foreground(t.Muted)
	case strings.HasPrefix(line, "diff --git"),
		strings.HasPrefix(line, "index "),
		strings.HasPrefix(line, "---"),
		strings.HasPrefix(line, "+++"),
		strings.HasPrefix(line, "new file"),
		strings.HasPrefix(line, "deleted file"),
		strings.HasPrefix(line, "rename "),
		strings.HasPrefix(line, "similarity "),
		strings.HasPrefix(line, "Binary files"):
		style = style.Foreground(t.Muted).Bold(true)
	default:
		style = style.Foreground(t.Fg)
	}
	return style.Render(line)
}

// stripDiffHeader drops git's plumbing lines (diff --git, index, ---/+++)
// before the first hunk; the pane title already names the file.
func stripDiffHeader(patch string) string {
	if i := strings.Index(patch, "\n@@"); i >= 0 && !strings.HasPrefix(patch, "@@") {
		return patch[i+1:]
	}
	return patch
}
