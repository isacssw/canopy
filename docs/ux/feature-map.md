# Canopy feature map

What Canopy does today, organised by the journeys a user goes through. Each item names the code that owns it so a
change can find its home. "Before" describes `main` at 644c911; the UX refresh (feat/ux-refresh) changes are
listed under each journey as **Now**.

## 1. First run and onboarding

- `canopy` with no `~/.config/canopy/config.json` prints the logo (`ui.PrintWelcome`), then opens the setup wizard
  (`internal/ui/setup.go`): welcome card → agent command (checked against `PATH` as you type) → profile name →
  "setup complete" with three next-step keys. The config is saved when the name is confirmed.
- After setup the dashboard opens. Before the refresh nothing explained the core loop beyond the status-bar keys.
- **Now:** setup is one screen: the agent command, prefilled with the first of `claude`, `codex`, `aider`,
  `gemini` found on `PATH`, with a live `PATH` check. Everything else defaults (`t` changes the theme later), and
  the dashboard opens straight away; `?` is the guide.

## 2. Worktrees

- The left panel lists every worktree of the repo (`worktree.List`), main first, each with branch, base
  (`main ← feat/x`) and agent state.
- `n` creates one: two prompts (branch, then base, default `main`), created next to the repo root as
  `../<branch-with-dashes>` (`model_actions.createWorktree`).
- `D` deletes one: confirm with `y`, then a 5-second countdown with undo, then the agent is killed and
  `git worktree remove` + branch delete run. The main worktree can't be deleted. **Now:** only `u`/`esc` undo,
  other keys keep working, the countdown sits on the row, and finishing never closes the view you're in.
- `R` refreshes the list (also happens after create/delete).
- `d` opens the diff view for the selected worktree (files on the left, coloured patch on the right, `tab` to
  switch focus, `e` to open the file in an editor at the first changed line).

## 3. Agents

- `r` runs an agent in the selected worktree: one profile starts at once, several open a picker. Each agent lives
  in a detached tmux session `canopy_<repo-hash>_<branch>` (`internal/agent`), polled every 500 ms.
- `a` attaches to the session (`tea.ExecProcess` + `tmux attach`), suspending Canopy until you detach.
- `i` sends a line of text when the agent is waiting. `x` kills it.
- Sessions outlive Canopy; on start Canopy reconnects to any it finds.
- `canopy status` prints the same state as JSON for scripts and canopy.nvim (public contract,
  `internal/status`).

## 4. Status and attention

- Before: idle `○`, running `●`, waiting `⚠`, done `✓`, error `✗` with a word under each row; an unread `●` badge;
  counts in the status bar.
- **Now:** one-line rows with a distinct symbol per state (waiting is `▲`), coloured by role; a waiting agent rings
  the bell and gets a footer note only if its row is scrolled out of view; header counts only when the list
  overflows; a crashed agent's output ends with `exit N`. `idle_timeout_secs` is unchanged.

## 5. Switching between agents and panes

- `j`/`k` or arrows move the selection; the right panel follows and shows the selected agent's live pane.
- Mouse: click a row, wheel scrolls the list or the output.
- **Now:** `J`/`K` scroll the output (the footer shows `↑ 40%  G live`), `G` returns to live output, `w` jumps to
  the next waiting agent, `enter` attaches or runs. Below 60 columns one pane shows at a time and `tab` switches.

## 6. Keys and command surface

- Before: hard-coded `msg.String()` switches per mode, a hand-written status bar, a hand-written `?` overlay and a
  hand-written `--help`, which had drifted (for example `e` missing from the overlay's main section).
- **Now:** one keymap (`internal/ui/keys.go`, Bubbles `key.Binding`) feeds the footer, the `?` guide, the command
  palette and the README table (tests check all of them). `ctrl+p` or `:` opens a fuzzy palette of every action
  with its key, marked `n/a` with a short reason when it doesn't apply; keys that don't apply say the same reason
  in the footer. The footer shows 2–4 keys for the selected agent's state, then `? help`.

## 7. Editor handoff

- Before: only from the diff view (`e`): `$NVIM` → remote-send to the parent nvim; `$EDITOR` (default `nvim`) with
  `+line`; VS Code/Cursor-family opened in the background with `--goto`.
- **Now:** `o` (and palette "Open worktree in editor") opens the selected worktree from the dashboard too. Editor
  resolution is `editor` in config → `$VISUAL` → `$EDITOR` → `nvim` → `vi`; terminal editors suspend Canopy with
  `tea.ExecProcess` and restore it with selection and mode intact; `editor_mode: "tmux-window"` /
  `"tmux-split"` opens the editor next to Canopy when it runs inside tmux. Missing editors produce an actionable
  message.

## 8. Config

- `~/.config/canopy/config.json`: `agents`, legacy `agent_command`, `left_panel_width`, `theme`, `output_colors`,
  `idle_timeout_secs`, `tmux_prefix`.
- **Now also:** `editor`, `editor_mode`, `reduce_motion`, `terminal_background`; themes `canopy` (default),
  `canopy-light`, `catppuccin`, `tokyo-night`, `gruvbox`, `nord`, with `github-dark`/`light` as aliases. Canopy
  paints the theme background; `t` previews themes over the live UI and saves the choice.

## 9. Quitting and cleanup

- `q`/`ctrl+c` quits; agents keep running in tmux. README documents removing sessions, worktrees and config.
- **Now:** the guide and palette say agents keep running; quitting during a pending delete asks for a second `q`.

## Core loop (what the guide teaches)

`n` worktree → `⏎` agent → `▲` needs you → `i`/`a` answer → `d` review (`o`/`e` in your editor) → `D` delete.
