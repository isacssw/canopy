package agent

import (
	"crypto/sha1"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/isacssw/canopy/internal/cmdline"
)

type Status int

const (
	StatusIdle Status = iota
	StatusRunning
	StatusWaiting // agent is asking for input
	StatusDone
	StatusError
)

func (s Status) String() string {
	switch s {
	case StatusIdle:
		return "idle"
	case StatusRunning:
		return "running"
	case StatusWaiting:
		return "waiting"
	case StatusDone:
		return "done"
	case StatusError:
		return "error"
	default:
		return "unknown"
	}
}

// CheckTmux verifies tmux is installed and available on PATH.
func CheckTmux() error {
	if _, err := exec.LookPath("tmux"); err != nil {
		return fmt.Errorf("tmux not found: install tmux to use canopy")
	}
	return nil
}

var sessionNameRe = regexp.MustCompile(`[^a-zA-Z0-9_-]`)

type agentFlavor int

const (
	agentFlavorUnknown agentFlavor = iota
	agentFlavorClaude
	agentFlavorCodex
)

var (
	codexChoiceLineRe  = regexp.MustCompile(`^[›>]\s*\d+\.\s+`)
	codexConfirmLineRe = regexp.MustCompile(`(?i)press enter to confirm or esc to`)
	codexSubmitLineRe  = regexp.MustCompile(`(?i)\benter to submit\b.*\besc to (interrupt|cancel)\b`)
	claudeChoiceLineRe = regexp.MustCompile(`^[❯›]\s+`)
	claudeYesNoLineRe  = regexp.MustCompile(`(?i)\byes\b.*\b(no|always)\b`)
	claudeYnPromptLine = regexp.MustCompile(`(?i)\b(y/n|y/N|Y/n|yes/no)\b`)
)

// SessionNameFor derives a deterministic, tmux-safe session name.
// A repo-root hash prefix prevents collisions across repos with the same branch name.
// Exported for use by the status subcommand and nvim plugin.
func SessionNameFor(repoRoot, branch, worktreePath string) string {
	h := sha1.Sum([]byte(repoRoot))
	repoHash := fmt.Sprintf("%x", h[:4])
	s := branch
	if s == "" {
		s = filepath.Base(worktreePath)
	}
	s = sessionNameRe.ReplaceAllString(s, "_")
	name := fmt.Sprintf("canopy_%s_%s", repoHash, s)
	if len(name) > 64 {
		name = name[:64]
	}
	return name
}

// CurrentTmuxSessionName returns the tmux session name for the current pane,
// or empty string when not running inside tmux or when it cannot be resolved.
func CurrentTmuxSessionName() string {
	pane := strings.TrimSpace(os.Getenv("TMUX_PANE"))
	if pane == "" {
		return ""
	}

	out, err := tmuxOutput("display-message", "-p", "-t", pane, "#{session_name}")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// Agent manages an AI coding process via a dedicated tmux session.
type Agent struct {
	mu                 sync.Mutex
	sessionName        string
	status             Status
	flavor             agentFlavor
	snapshot           string
	onChange           func()
	stopPoll           chan struct{}
	lastSnapshotChange time.Time
	idleTimeoutSecs    int
	pendingStatus      Status
	pendingStatusCount int
}

const (
	pollIntervalFast   = 500 * time.Millisecond
	pollIntervalMedium = time.Second
	pollIntervalSlow   = 2 * time.Second
)

// SetIdleTimeout configures the agent-agnostic idle timeout. When the tmux
// pane snapshot has not changed for secs seconds, a Running status is
// overridden to Waiting. Set to 0 to disable.
func (a *Agent) SetIdleTimeout(secs int) {
	a.mu.Lock()
	a.idleTimeoutSecs = secs
	a.mu.Unlock()
}

func New() *Agent {
	return &Agent{status: StatusIdle}
}

// NewWithState returns an agent that isn't backed by a tmux session, fixed at
// status with snapshot as its output. The UI uses it for theme previews and
// tests; it never polls.
func NewWithState(status Status, snapshot string) *Agent {
	return &Agent{status: status, snapshot: snapshot}
}

// RunTmux runs a tmux command against the current tmux server, for UI actions
// on the user's own tmux (opening an editor in a new window or split).
func RunTmux(args ...string) error {
	out, err := tmuxCombinedOutput(args...)
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf("tmux %s: %s", args[0], msg)
	}
	return nil
}

// SetOnChange registers a callback fired when status or snapshot changes.
func (a *Agent) SetOnChange(cb func()) {
	a.mu.Lock()
	a.onChange = cb
	a.mu.Unlock()
}

// Seams for tests: every tmux call in this package goes through these.
var (
	tmuxRun            = func(args ...string) error { return exec.Command("tmux", args...).Run() }
	tmuxOutput         = func(args ...string) ([]byte, error) { return exec.Command("tmux", args...).Output() }
	tmuxCombinedOutput = func(args ...string) ([]byte, error) { return exec.Command("tmux", args...).CombinedOutput() }
)

// SessionTarget is the -t argument for exactly this session (and its active
// pane). A bare name also matches any session it's a prefix of, so killing
// "feat_login" could kill "feat_login2".
func SessionTarget(name string) string { return "=" + name + ":" }

// sendText types text into a session as is, without Enter.
func sendText(name, text string) error {
	// tmux reads a trailing ; as its command separator, even with -l.
	if strings.HasSuffix(text, ";") {
		text = strings.TrimSuffix(text, ";") + `\;`
	}
	// -l stops tmux interpreting key names; -- lets text start with a dash.
	return tmuxRun("send-keys", "-t", SessionTarget(name), "-l", "--", text)
}

// pane is what one look at a session's pane shows.
type pane struct {
	dead       bool // the process exited (remain-on-exit keeps the pane)
	exitStatus int
	flavor     agentFlavor // of the command running now
	snapshot   string
}

// readPane reads a session's state and output with one tmux process.
// captureArgs are extra capture-pane flags. It fails when the session is gone:
// display-message alone succeeds then, but capture-pane doesn't.
func readPane(name string, captureArgs ...string) (pane, error) {
	target := SessionTarget(name)
	args := append([]string{
		"display-message", "-t", target, "-p", "#{pane_dead},#{pane_dead_status},#{pane_current_command}", ";",
		"capture-pane", "-t", target, "-p",
	}, captureArgs...)
	out, err := tmuxOutput(args...)
	if err != nil {
		return pane{}, err
	}
	state, snapshot, _ := strings.Cut(string(out), "\n")
	p := pane{snapshot: trimSnapshot(snapshot)}
	if parts := strings.SplitN(state, ",", 3); len(parts) == 3 {
		p.dead = parts[0] == "1"
		p.exitStatus, _ = strconv.Atoi(parts[1])
		p.flavor = detectAgentFlavor(parts[2])
	}
	return p, nil
}

// status is the pane's agent state, for an agent of the given flavor.
func (p pane) status(flavor agentFlavor) Status {
	if p.dead {
		return detectStatus("", true, p.exitStatus, flavor)
	}
	return detectStatus(ansi.Strip(p.snapshot), false, 0, flavor)
}

// Reconnect checks whether a tmux session for this worktree already exists
// (e.g. from a previous canopy instance) and resumes polling if so.
// Returns true if an existing session was found.
func (a *Agent) Reconnect(workdir, branch, repoRoot, tmuxPrefix string) bool {
	name := SessionNameFor(repoRoot, branch, workdir)
	if current := CurrentTmuxSessionName(); current != "" && current == name {
		return false
	}
	p, err := readPane(name, "-e", "-S", "-200")
	if err != nil {
		return false
	}
	initialStatus := StatusRunning
	if p.dead {
		initialStatus = p.status(p.flavor)
	}

	a.mu.Lock()
	a.sessionName = name
	a.status = initialStatus
	a.flavor = p.flavor
	a.stopPoll = make(chan struct{})
	a.pendingStatus = StatusIdle
	a.pendingStatusCount = 0
	stop := a.stopPoll
	a.mu.Unlock()

	target := SessionTarget(name)
	_ = tmuxRun("set-option", "-t", target, "mouse", "on")
	if tmuxPrefix != "" {
		_ = tmuxRun("set-option", "-t", target, "prefix", tmuxPrefix)
	}

	if initialStatus == StatusRunning {
		go a.pollLoop(stop)
	} else {
		// The agent already exited: show its last output instead of an empty pane.
		a.mu.Lock()
		a.snapshot = p.snapshot
		a.mu.Unlock()
	}
	return true
}

func (a *Agent) Status() Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.status
}

// Snapshot returns the most recent trimmed capture-pane output.
func (a *Agent) Snapshot() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshot
}

// SessionName returns the active tmux session name, or empty string when idle.
func (a *Agent) SessionName() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.sessionName
}

// Start creates a tmux session and launches the agent command inside it.
func (a *Agent) Start(workdir, command, branch, repoRoot, tmuxPrefix string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.status == StatusRunning || a.status == StatusWaiting {
		return nil
	}

	name := SessionNameFor(repoRoot, branch, workdir)

	// Kill any stale orphan session from a previous crash
	target := SessionTarget(name)
	if err := tmuxRun("has-session", "-t", target); err == nil {
		_ = tmuxRun("kill-session", "-t", target)
	}

	out, err := tmuxCombinedOutput("new-session", "-d", "-s", name, "-c", workdir, "-x", "220", "-y", "50")
	if err != nil {
		return fmt.Errorf("tmux new-session: %w — %s", err, strings.TrimSpace(string(out)))
	}

	// Keep pane alive after the process exits so we can read the exit status
	_ = tmuxRun("set-option", "-t", target, "remain-on-exit", "on")
	_ = tmuxRun("set-option", "-t", target, "mouse", "on")
	_ = tmuxRun("set-option", "-t", target, "history-limit", "5000")
	if tmuxPrefix != "" {
		_ = tmuxRun("set-option", "-t", target, "prefix", tmuxPrefix)
	}

	launchCmd := strings.TrimSpace(command)
	if launchCmd == "" {
		launchCmd = "claude"
	}

	flavor := detectAgentFlavor(launchCmd)
	if err := sendText(name, launchCmd); err != nil {
		_ = tmuxRun("kill-session", "-t", target)
		return fmt.Errorf("tmux send-keys: %w", err)
	}
	if err := tmuxRun("send-keys", "-t", target, "Enter"); err != nil {
		_ = tmuxRun("kill-session", "-t", target)
		return fmt.Errorf("tmux send-keys enter: %w", err)
	}

	a.sessionName = name
	a.status = StatusRunning
	a.flavor = flavor
	a.snapshot = ""
	a.lastSnapshotChange = time.Time{}
	a.stopPoll = make(chan struct{})
	a.pendingStatus = StatusIdle
	a.pendingStatusCount = 0
	go a.pollLoop(a.stopPoll)

	return nil
}

// Send writes text to the agent's tmux session as literal keystrokes.
func (a *Agent) Send(text string) {
	a.mu.Lock()
	name := a.sessionName
	a.mu.Unlock()
	if name == "" {
		return
	}
	_ = sendText(name, text)
	_ = tmuxRun("send-keys", "-t", SessionTarget(name), "Enter")
}

// Press sends one key to the agent without Enter, e.g. a menu choice "2".
func (a *Agent) Press(key string) {
	a.mu.Lock()
	name := a.sessionName
	a.mu.Unlock()
	if name == "" {
		return
	}
	_ = sendText(name, key)
}

// Kill terminates the tmux session and stops polling.
func (a *Agent) Kill() {
	a.mu.Lock()
	name := a.sessionName
	a.mu.Unlock()
	if name == "" {
		return
	}

	a.stopPolling()
	_ = tmuxRun("kill-session", "-t", SessionTarget(name))

	a.mu.Lock()
	a.status = StatusIdle
	a.sessionName = ""
	a.flavor = agentFlavorUnknown
	a.pendingStatus = StatusIdle
	a.pendingStatusCount = 0
	cb := a.onChange
	a.mu.Unlock()

	if cb != nil {
		cb()
	}
}

// Reset clears state and kills any existing session.
func (a *Agent) Reset() {
	a.mu.Lock()
	name := a.sessionName
	a.mu.Unlock()

	a.stopPolling()
	if name != "" {
		_ = tmuxRun("kill-session", "-t", SessionTarget(name))
	}

	a.mu.Lock()
	a.status = StatusIdle
	a.snapshot = ""
	a.sessionName = ""
	a.flavor = agentFlavorUnknown
	a.pendingStatus = StatusIdle
	a.pendingStatusCount = 0
	a.mu.Unlock()
}

// stopPolling closes the poll channel exactly once; safe to call concurrently.
func (a *Agent) stopPolling() {
	a.mu.Lock()
	ch := a.stopPoll
	a.stopPoll = nil
	a.mu.Unlock()
	if ch != nil {
		close(ch)
	}
}

func (a *Agent) pollLoop(stop <-chan struct{}) {
	interval := pollIntervalFast
	idleTicks := 0
	timer := time.NewTimer(interval)
	defer timer.Stop()
	for {
		select {
		case <-stop:
			return
		case <-timer.C:
			keepPolling, changed, status := a.tick()
			if !keepPolling {
				return
			}
			if changed {
				idleTicks = 0
			} else {
				idleTicks++
			}

			switch {
			case status == StatusDone || status == StatusError:
				interval = pollIntervalMedium
			case idleTicks >= 20:
				interval = pollIntervalSlow
			case idleTicks >= 6:
				interval = pollIntervalMedium
			default:
				interval = pollIntervalFast
			}
			timer.Reset(interval)
		}
	}
}

// tick captures pane state and updates status.
// Returns keepPolling, changed, status.
func (a *Agent) tick() (bool, bool, Status) {
	a.mu.Lock()
	name := a.sessionName
	a.mu.Unlock()
	if name == "" {
		return false, false, StatusIdle
	}

	// Visible screen plus 200 lines of scrollback, with ANSI colour codes. A dead
	// pane is captured once more so its final output stays visible.
	p, err := readPane(name, "-e", "-S", "-200")
	if err != nil {
		// Session disappeared without remain-on-exit — treat as done.
		a.mu.Lock()
		if a.sessionName == name { // guard against concurrent Kill()
			a.status = StatusDone
			a.sessionName = ""
		}
		cb := a.onChange
		a.mu.Unlock()
		if cb != nil {
			cb()
		}
		return false, true, StatusDone
	}

	a.mu.Lock()
	if a.sessionName != name {
		// Kill() was called while we were polling — don't overwrite its state
		a.mu.Unlock()
		return false, false, StatusIdle
	}
	if p.flavor != agentFlavorUnknown {
		a.flavor = p.flavor
	}
	newStatus := p.status(a.flavor)
	if !p.dead && a.snapshot != p.snapshot {
		a.lastSnapshotChange = time.Now()
	}
	if newStatus == StatusRunning &&
		a.idleTimeoutSecs > 0 &&
		!a.lastSnapshotChange.IsZero() &&
		time.Since(a.lastSnapshotChange) >= time.Duration(a.idleTimeoutSecs)*time.Second {
		newStatus = StatusWaiting
	}
	newStatus = stabilizeInteractiveStatus(
		a.status,
		newStatus,
		&a.pendingStatus,
		&a.pendingStatusCount,
	)
	changed := a.status != newStatus || a.snapshot != p.snapshot
	if p.snapshot != "" || !p.dead {
		a.snapshot = p.snapshot
	}
	a.status = newStatus
	cb := a.onChange
	a.mu.Unlock()

	if changed && cb != nil {
		cb()
	}

	if newStatus == StatusDone || newStatus == StatusError {
		a.stopPolling()
		return false, changed, newStatus
	}
	return true, changed, newStatus
}

// detectStatus infers agent state from the tmux pane snapshot.
func detectStatus(snapshot string, paneDead bool, paneDeadStatus int, flavor agentFlavor) Status {
	if paneDead {
		if paneDeadStatus == 0 {
			return StatusDone
		}
		return StatusError
	}

	lines := snapshotTail(snapshot, 12)
	switch flavor {
	case agentFlavorClaude:
		if hasClaudeWaitingPrompt(lines) {
			return StatusWaiting
		}
	case agentFlavorCodex:
		if hasCodexWaitingPrompt(lines) {
			return StatusWaiting
		}
	default:
		if hasClaudeWaitingPrompt(lines) || hasCodexWaitingPrompt(lines) {
			return StatusWaiting
		}
	}

	return StatusRunning
}

func snapshotTail(snapshot string, maxLines int) []string {
	lines := strings.Split(snapshot, "\n")
	if len(lines) <= maxLines {
		return lines
	}
	return lines[len(lines)-maxLines:]
}

func hasCodexWaitingPrompt(lines []string) bool {
	hasChoice := false
	hasFooter := false
	hasPromptHeading := false

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		l := strings.ToLower(line)
		if strings.HasPrefix(l, "would you like to ") {
			hasPromptHeading = true
		}
		if strings.HasPrefix(l, "• waiting") {
			return true
		}
		if codexConfirmLineRe.MatchString(line) || codexSubmitLineRe.MatchString(line) {
			hasFooter = true
		}
		if codexChoiceLineRe.MatchString(line) {
			hasChoice = true
		}
	}

	return hasPromptHeading || hasFooter || (hasChoice && hasFooter)
}

// isClaudeWaiting detects Claude Code's specific input prompt patterns.
// These appear at the bottom of the pane when Claude needs user input.
func hasClaudeWaitingPrompt(lines []string) bool {
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Claude Code's ? prompt for confirmations
		// e.g. "? Do you want to proceed?"
		if strings.HasPrefix(line, "? ") {
			return true
		}

		// ❯/› marks selections or input cursor in Claude Code prompts.
		if claudeChoiceLineRe.MatchString(line) {
			return true
		}

		// Yes/No/Always option rows rendered for tool-use confirmations.
		if claudeYesNoLineRe.MatchString(line) || claudeYnPromptLine.MatchString(line) {
			return true
		}

		// Bare input cursor prompt.
		if line == ">" {
			return true
		}

		// Pager-style continue prompt.
		if strings.Contains(line, "Press Enter to continue") {
			return true
		}
	}

	return false
}

func stabilizeInteractiveStatus(current, detected Status, pending *Status, count *int) Status {
	if current == detected {
		*pending = StatusIdle
		*count = 0
		return detected
	}
	if !isInteractiveStatus(current) || !isInteractiveStatus(detected) {
		*pending = StatusIdle
		*count = 0
		return detected
	}

	if *pending != detected {
		*pending = detected
		*count = 1
		return current
	}

	*count++
	if *count < 2 {
		return current
	}
	*pending = StatusIdle
	*count = 0
	return detected
}

func isInteractiveStatus(s Status) bool {
	return s == StatusRunning || s == StatusWaiting
}

func detectAgentFlavor(command string) agentFlavor {
	command = strings.TrimSpace(command)
	if command == "" {
		return agentFlavorUnknown
	}

	fields := cmdline.Fields(command)
	candidates := make([]string, 0, 2)
	if len(fields) > 0 {
		candidates = append(candidates, fields[0])
	}
	if len(fields) > 1 && (strings.EqualFold(fields[0], "npx") || strings.EqualFold(fields[0], "pnpm")) {
		candidates = append(candidates, fields[1])
	}

	for _, c := range candidates {
		base := strings.ToLower(filepath.Base(c))
		base = strings.TrimSuffix(base, ".exe")
		switch base {
		case "claude", "claude-code":
			return agentFlavorClaude
		case "codex", "codex-cli":
			return agentFlavorCodex
		}
	}

	lower := strings.ToLower(command)
	switch {
	case strings.Contains(lower, "claude"):
		return agentFlavorClaude
	case strings.Contains(lower, "codex"):
		return agentFlavorCodex
	default:
		return agentFlavorUnknown
	}
}

// trimSnapshot strips trailing whitespace per line and trailing blank lines.
// tmux capture-pane pads every line to the full pane width.
func trimSnapshot(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// ProbeSession checks whether a tmux session exists and determines its status
// without instantiating a full Agent. Returns the status string and whether the
// session is active. This is used by the `canopy status --json` subcommand.
func ProbeSession(sessionName string) (status string, active bool) {
	p, err := readPane(sessionName, "-S", "-50")
	if err != nil {
		return StatusIdle.String(), false
	}
	return p.status(p.flavor).String(), true
}
