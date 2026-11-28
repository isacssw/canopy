# canopy

**One view. All your agents.**

[![Go Report Card](https://goreportcard.com/badge/github.com/isacssw/canopy)](https://goreportcard.com/report/github.com/isacssw/canopy)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux-blue)

![Canopy: worktrees on the left, the selected agent asking a question on the right](assets/dashboard.png)

Canopy is a terminal UI for running several AI coding agents at once. Each agent works in its own git worktree and
tmux session; Canopy shows them all in one list, tells you which one needs you, and lets you answer, review the
diff and clean up without leaving the view.

It works with any terminal agent: Claude Code, Codex, Aider, Gemini CLI or your own script. It never talks to an
AI provider, and quitting it doesn't stop your agents.

## Install

macOS or Linux, with [tmux](https://github.com/tmux/tmux) and git.

```bash
brew install isacssw/tap/canopy
```

Or `curl -fsSL https://raw.githubusercontent.com/isacssw/canopy/main/install.sh | sh`, or
`go install github.com/isacssw/canopy/cmd/canopy@latest`.

## Quick start

1. `cd` into a git repo and run `canopy`.
2. Pick the agent command to run (prefilled with the first of `claude`, `codex`, `aider` or `gemini` it finds).
3. Press `n`, type a branch name, press `⏎`. Canopy creates the worktree and starts the agent in it.
4. Press `?` for the guide, or `ctrl+p` for every command.

## The loop

| | |
|---|---|
| **See what needs you** | Each row shows its agent's state: `●` running, `▲` waiting, `✓` done, `✗` error, `○` idle. A waiting agent rings the bell; `w` jumps to the next one. |
| **Answer** | `1–9` picks an option from the agent's menu, `i` replies in one line, `⏎` attaches to the session (`ctrl+b d` brings you back). |
| **Review** | `d` shows the worktree's diff in place. `[ ]` steps through files, `e` opens one in your editor at the change. |
| **Start more** | `n` creates a worktree from the main branch and starts the agent (`tab` picks another base). |
| **Clean up** | `D` deletes the worktree, with 5 seconds to undo (`u`). |

![The diff of the selected worktree, shown next to the list](assets/diff.png)

## Keys

| Key | Action |
|-----|--------|
| `j/k` | Move through worktrees |
| `J/K` | Scroll the agent output |
| `w` | Next agent waiting for you |
| `⏎` | Attach, or run an agent if none is running |
| `1–9` | Answer a numbered menu |
| `i` | Reply |
| `x` | Stop the agent |
| `n` | New worktree |
| `d` | Diff |
| `o` | Open the worktree in your editor |
| `D` | Delete the worktree |
| `ctrl+p` | Every command (`:` works too) |
| `t` | Theme |
| `?` | Guide |
| `q` | Quit (agents keep running) |

<details>
<summary>Every key</summary>

The same list as `canopy --help`.

| Group | Keys |
|-------|------|
| Move | `k/↑` up, `j/↓` down, `w` next waiting, `J/pgdn` scroll down, `K/pgup` scroll up, `G` live, `tab` list/output (narrow windows) |
| Agents | `⏎` attach / run, `1–9` answer, `r` run, `a` attach, `i` reply, `x` stop |
| Worktrees | `n` new, `d` diff, `o` editor, `D` delete, `u` undo, `R` refresh |
| Reviewing a diff | `[ ]` file, `J/K` scroll, `g` top, `G` bottom, `e` edit, `esc` back |
| Canopy | `ctrl+p` commands, `t` theme, `?` help, `q` quit |

In a diff, `j/k` moves to the next worktree's diff and `D` deletes straight from review. The mouse works too: click
a row, scroll the list or the output.

</details>

## Themes

![The theme picker previewing Catppuccin Mocha](assets/themes.png)

`t` previews themes live and saves your pick: `canopy` (default), `canopy-light`, `catppuccin`, `tokyo-night`,
`gruvbox` and `nord`. Every theme keeps text at 4.5:1 contrast or better. Canopy paints the theme's background;
set `"terminal_background": true` to keep yours. With [`NO_COLOR`](https://no-color.org) set, it draws no colour.

## Editor handoff

`o` opens the worktree in your editor; `e` in a diff opens the file at its first change. The editor is `editor` in
the config, then `$VISUAL`, `$EDITOR`, `nvim`, `vi`.

- Terminal editors take over the terminal, and Canopy comes back as you left it. With
  `"editor_mode": "tmux-window"` or `"tmux-split"` they open beside Canopy instead (when it runs in tmux).
- Inside Neovim (as with [canopy.nvim](https://github.com/isacssw/canopy.nvim)), files open in that Neovim.
- VS Code, Cursor, VSCodium, Windsurf, Zed and other GUI editors open in the background at the right line.

## Configuration

Setup writes `~/.config/canopy/config.json`. A minimal one:

```json
{
  "agents": [{ "name": "claude", "command": "claude" }]
}
```

With several agents, `r` asks which to run.

<details>
<summary>All settings</summary>

| Field | Default | What it does |
|-------|---------|--------------|
| `agents` | | Agent profiles, each a `name` and a `command` with flags. |
| `theme` | `"canopy"` | UI theme. `t` changes it and saves it here. `github-dark` and `light` still work as aliases. |
| `editor` | | Editor command for `o` and `e`, such as `"nvim"` or `"code --wait"`. Overrides `$VISUAL` and `$EDITOR`. |
| `editor_mode` | `"suspend"` | `"suspend"` hands a terminal editor the terminal; `"tmux-window"` or `"tmux-split"` open it beside Canopy. |
| `idle_timeout_secs` | `0` | Show an agent as waiting after this many seconds without output. Useful for agents other than Claude Code and Codex. `0` turns it off. |
| `tmux_prefix` | tmux's (`C-b`) | Prefix key for Canopy's sessions, such as `"C-Space"`, so you don't need a double prefix inside tmux. |
| `output_colors` | `"adaptive"` | `"adaptive"` maps agent colours into the theme, `"preserve"` keeps them, `"plain"` strips them. Defaults to `"plain"` with `NO_COLOR`, and `"preserve"` with `terminal_background` on a dark theme. |
| `terminal_background` | `false` | Keep your terminal's background instead of the theme's. |
| `reduce_motion` | `false` | No spinners or cursor blink. `CANOPY_REDUCE_MOTION=1` does the same. |
| `left_panel_width` | longest branch, 24–36 | Width of the worktree list in columns, at least `20`. |
| `agent_command` | | Legacy single command, used when `agents` isn't set. |

</details>

## More

<details>
<summary>Agent support</summary>

Canopy runs any command that works in a terminal. What differs is how it knows an agent is **waiting**:

- **Claude Code** and **Codex**: Canopy recognises their prompts and approvals.
- **Anything else**: the same patterns may match; set `idle_timeout_secs` so an agent that goes quiet shows as
  waiting.

Detection follows the command, so `claude --dangerously-skip-permissions` or `npx codex` work too. **done** and
**error** come from the exit code and work for every agent.

</details>

<details>
<summary>How it works</summary>

Each agent runs in a detached tmux session named `canopy_<repo-hash>_<branch>`, so the same branch in two repos
never collides. Canopy shows a live snapshot of the pane and reconnects to running sessions when it starts. You
can always reach one directly with `tmux attach -t <session>`.

Inside tmux, Canopy's sessions are nested: press `ctrl+b` twice, then `d`, to detach, or set `tmux_prefix`.

`canopy status` prints every worktree and agent as JSON and exits. It's what canopy.nvim and scripts read: each
worktree has `path`, `branch`, `is_main`, `base_branch` and an `agent` with `session`, `status` (`idle`,
`running`, `waiting`, `done` or `error`) and `active`; `summary` counts agents per status.

</details>

<details>
<summary>Updating and uninstalling</summary>

Update the way you installed: `brew upgrade isacssw/tap/canopy`, rerun the install script, or rerun
`go install`. `canopy --version` shows what you run. Agents keep running; reopen Canopy to reconnect.

To uninstall, `brew uninstall canopy` or delete the binary (`~/.local/bin/canopy` from the script,
`$(go env GOPATH)/bin/canopy` from Go). Then, if you want everything gone: `rm -r ~/.config/canopy`, stop sessions
from `tmux ls | grep '^canopy_'` with `tmux kill-session -t <name>`, and remove worktrees with
`git worktree remove <path>`.

</details>

Canopy is pre-1.0 and has one maintainer. Until 1.0, a minor release may change the config format; the
[changelog](CHANGELOG.md) says when.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Bug reports and ideas are welcome.

## License

[MIT](LICENSE)
