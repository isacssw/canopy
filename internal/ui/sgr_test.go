package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"github.com/isacssw/canopy/internal/agent"
	"github.com/isacssw/canopy/internal/worktree"
)

func TestCellsMatchesStringWidth(t *testing.T) {
	for _, s := range []string{
		"", "plain", "\x1b[1;31mred\x1b[0m", "日本語 ok", "a\u0301b", "1\ufe0f\u20e3 key", "🏳️‍🌈x", "● done…",
		"\x1b]8;;http://example.com\x1b\\link\x1b]8;;\x1b\\", "a\tb", "x\x1b[31m\u0301y", "\x1b[2Kz", "\x1b[",
	} {
		if got, want := cells(s), ansi.StringWidth(s); got != want {
			t.Errorf("cells(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestPenKeepsTheOpenStyle(t *testing.T) {
	cases := map[string]string{
		"plain":                                   "",
		"\x1b[31mred":                             "\x1b[31m",
		"\x1b[31mred\x1b[39m":                     "",
		"\x1b[1;4:3mx\x1b[22m":                    "\x1b[4:3m",
		"\x1b[0;38;5;0;1mx":                       "\x1b[1;38;5;0m",
		"\x1b[38;2;0;0;0;48;5;9mx\x1b[49m":        "\x1b[38;2;0;0;0m",
		"\x1b[38:2::1:2:3m\x1b[7m\x1b[27m":        "\x1b[38:2::1:2:3m",
		"\x1b[97;104mx\x1b[m":                     "",
		"\x1b[58;5;3;4mx\x1b[59m\x1b[24m\x1b[93m": "\x1b[93m",
		"\x1b[38m\x1b[38;5m\x1b[:m":               "\x1b[5m", // malformed; must not panic
	}
	for in, want := range cases {
		var p pen
		p.write(in)
		if got := p.sequence(); got != want {
			t.Errorf("after %q the open style is %q, want %q", in, got, want)
		}
	}
}

// outputModel shows one agent with the given output.
func outputModel(w, h int, output string) *Model {
	m := newTestModel(w, h, entry{wt: worktree.Worktree{Path: "/tmp/x", Branch: "feat/x"}, agent: agent.NewWithState(agent.StatusRunning, output)})
	m.syncOutputViewport()
	m.outputVP.GotoBottom()
	return m
}

func TestStyleOpenedAboveTheFoldStillApplies(t *testing.T) {
	m := outputModel(100, 14, "\x1b[31mred"+strings.Repeat("\nstill red", 40))
	for i, l := range m.visibleOutput() {
		if want := "\x1b[38;2;242;119;122mstill red\x1b[0m"; l != want {
			t.Fatalf("visible line %d = %q, want %q", i, l, want)
		}
	}
}

func TestPlainOutputHasNoStrayEllipsis(t *testing.T) {
	m := outputModel(100, 14, "short\n"+strings.Repeat("x", 300))
	m.outputColors = outputColorModePlain
	out := m.visibleOutput()
	if got := ansi.Strip(out[0]); got != "short" {
		t.Fatalf("a short line next to a long one = %q, want it untouched", got)
	}
	if !strings.HasSuffix(ansi.Strip(out[1]), "…") {
		t.Fatalf("a line wider than the pane should end in …: %q", out[1])
	}
}

// BenchmarkAgentUpdate is what happens each time an agent prints: 12 worktrees,
// 250 lines of coloured output, a 200×50 window.
func BenchmarkAgentUpdate(b *testing.B) {
	var entries []entry
	for i := range 12 {
		entries = append(entries, entry{
			wt:    worktree.Worktree{Path: fmt.Sprintf("/tmp/wt-%d", i), Branch: fmt.Sprintf("feat/example-%d", i)},
			agent: agent.New(),
		})
	}
	m := newTestModel(200, 50, entries...)
	line := "\x1b[32m●\x1b[0m \x1b[1mUpdate\x1b[0m(internal/http/client.go) \x1b[38;2;152;195;121m\"retry\"\x1b[39m \x1b[38;5;245m// backoff client session\x1b[0m\n"
	var output [2]string
	for i := range output {
		output[i] = strings.Repeat(line, 249) + fmt.Sprint(i)
	}
	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		m.entries[0].agent = agent.NewWithState(agent.StatusRunning, output[i%2])
		m.entries[0].prevStatus = agent.StatusRunning
		m.Update(agentChangedMsg{wtPath: "/tmp/wt-0"})
		_ = m.View()
	}
}
