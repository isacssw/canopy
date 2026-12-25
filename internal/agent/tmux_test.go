package agent

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// fakeTmux replaces tmux with a server that has the given sessions. Like tmux,
// a target without = matches any session it's a prefix of. It returns the
// commands run so far.
func fakeTmux(t *testing.T, sessions map[string]string) *[][]string {
	t.Helper()
	calls := &[][]string{}
	find := func(args []string) (string, bool) {
		target := args[slices.Index(args, "-t")+1]
		if name, exact := strings.CutPrefix(target, "="); exact {
			out, ok := sessions[strings.TrimSuffix(name, ":")]
			return out, ok
		}
		for name, out := range sessions {
			if strings.HasPrefix(name, target) {
				return out, true
			}
		}
		return "", false
	}
	output := func(args ...string) ([]byte, error) {
		*calls = append(*calls, args)
		out, ok := find(args)
		if !ok {
			return nil, errors.New("can't find session")
		}
		return []byte(out), nil
	}
	origRun, origOutput := tmuxRun, tmuxOutput
	t.Cleanup(func() { tmuxRun, tmuxOutput = origRun, origOutput })
	tmuxOutput = output
	tmuxRun = func(args ...string) error { _, err := output(args...); return err }
	return calls
}

func TestSessionsWithACommonPrefixStayApart(t *testing.T) {
	login := SessionNameFor("/tmp/project", "feat/login", "")
	fakeTmux(t, map[string]string{login + "2": "0,,claude\n? Do you want to proceed?\n"})
	t.Setenv("TMUX_PANE", "")

	if status, active := ProbeSession(login); active || status != "idle" {
		t.Errorf("ProbeSession(feat/login) = %q, %v; it took feat/login2's session", status, active)
	}
	if New().Reconnect("/tmp/login", "feat/login", "/tmp/project", "") {
		t.Error("feat/login reconnected to feat/login2's session")
	}
	if status, active := ProbeSession(login + "2"); !active || status != "waiting" {
		t.Errorf("ProbeSession(feat/login2) = %q, %v; want waiting, true", status, active)
	}
}

func TestKillTargetsExactlyOneSession(t *testing.T) {
	calls := fakeTmux(t, map[string]string{"canopy_x_login": ""})
	a := &Agent{sessionName: "canopy_x_login", status: StatusRunning}
	a.Kill()
	want := [][]string{{"kill-session", "-t", "=canopy_x_login:"}}
	if !reflect.DeepEqual(*calls, want) {
		t.Fatalf("Kill() ran %q, want %q", *calls, want)
	}
}

func TestReplyReachesTheAgentAsTyped(t *testing.T) {
	calls := fakeTmux(t, map[string]string{"s": ""})
	a := &Agent{sessionName: "s"}
	for text, typed := range map[string]string{
		"- keep the API": "- keep the API", // not flags
		"int x = 1;":     `int x = 1\;`,    // tmux's escape for a literal trailing ;
		"a; b":           "a; b",           // only a trailing ; is special
	} {
		*calls = nil
		a.Send(text)
		want := [][]string{
			{"send-keys", "-t", "=s:", "-l", "--", typed},
			{"send-keys", "-t", "=s:", "Enter"},
		}
		if !reflect.DeepEqual(*calls, want) {
			t.Errorf("Send(%q) ran %q, want %q", text, *calls, want)
		}
	}
}

func TestTickReadsStateAndOutput(t *testing.T) {
	cases := []struct {
		pane     string
		want     Status
		snapshot string
	}{
		{"0,,claude\nworking   \n\n", StatusRunning, "working"},
		{"1,0,claude\nbye\n", StatusDone, "bye"},
		{"1,7,claude\noops\n", StatusError, "oops"},
	}
	for _, tc := range cases {
		fakeTmux(t, map[string]string{"s": tc.pane})
		a := &Agent{sessionName: "s", status: StatusRunning}
		a.tick()
		if a.Status() != tc.want || a.Snapshot() != tc.snapshot {
			t.Errorf("tick(%q) = %v %q, want %v %q", tc.pane, a.Status(), a.Snapshot(), tc.want, tc.snapshot)
		}
	}
}

func TestAgentIsDoneWhenItsSessionDisappears(t *testing.T) {
	fakeTmux(t, nil)
	a := &Agent{sessionName: "gone", status: StatusRunning, snapshot: "last words"}
	if keep, changed, _ := a.tick(); keep || !changed {
		t.Fatalf("tick() keep = %v, changed = %v; want polling to stop and the view to update", keep, changed)
	}
	if a.Status() != StatusDone || a.Snapshot() != "last words" {
		t.Fatalf("after its session closed: %v %q, want done with its last output", a.Status(), a.Snapshot())
	}
}

func TestReconnectShowsOutputRightAway(t *testing.T) {
	t.Setenv("TMUX_PANE", "")
	name := SessionNameFor("/tmp/project", "feat/example", "")
	fakeTmux(t, map[string]string{name: "0,,claude\nworking\n"})
	a := New()
	if !a.Reconnect("/tmp/example", "feat/example", "/tmp/project", "") {
		t.Fatal("Reconnect() = false, want the running session")
	}
	defer a.stopPolling()
	if a.Status() != StatusRunning || a.Snapshot() != "working" {
		t.Fatalf("after Reconnect: %v %q, want running with its output", a.Status(), a.Snapshot())
	}
}
