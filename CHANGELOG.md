# Changelog

Notable changes to Canopy, newest first. Canopy follows [Semantic Versioning](https://semver.org); until 1.0, a minor version may change the config format, and such changes are called out here.

A `feat` or `fix` PR adds a line under **Unreleased** describing the change from a user's point of view. At release, **Unreleased** becomes the new version's heading.

## Unreleased

- Fixed: Canopy could crash on agent output that used colour index 0 or a truecolor value with no red, and showed other 256-colour and truecolor text in the wrong colours. Both now map to the theme (`output_colors: "adaptive"`, the default).
- Fixed: stopping, restarting or deleting an agent could kill another worktree's agent whose branch name starts with the same text (`feat/login` and `feat/login2`), and a worktree without an agent could show that other agent's output.
- Fixed: a reply that starts with `-` was dropped, and one that ends with `;` lost it.
- Fixed: an agent whose tmux session was closed outside Canopy stayed "running" with empty output. It's now done and keeps its last output.
- Fixed: `d` showed unnamed files, wrong counts or nothing with git settings such as `diff.mnemonicPrefix`, `diff.noprefix`, `color.ui=always` or an external diff tool. It also left out new files with non-ASCII names, and split a file in two when its text contained `diff --git`.
- Fixed: `output_colors` had no effect when set: every value kept the agent's own colours. `plain` and `adaptive` now work.
- Faster: drawing an update takes about a tenth of the time, agent output shows as soon as Canopy starts instead of half a second later, `d` opens in about half the time, and `canopy status` is over three times faster with a dozen worktrees.

## 0.8.0 (2026-11-28)

- A calmer dashboard: no panel boxes, compact one-line worktree rows in a stable order, state as symbols, and a footer with only the keys that matter for the selected agent plus `? help`. The header says `▲ 1  w` only when a waiting agent is out of view.
- `d` shows the diff in the output pane while the worktree list stays: `j/k` moves to the next worktree's diff, `[ ]` steps through files and `D` deletes straight from review. Git's header lines are hidden.
- `n` is a one-line prompt in the footer: type a branch, `⏎` creates it from the main branch and starts the agent (`tab` picks another base). `i` replies in the same footer prompt, so the agent's question stays in view. `D` no longer asks for confirmation; the 5-second undo is the safety net.
- Each action has one short label shared by the footer, the palette and the `?` guide; the guide teaches only the core keys, and `canopy --help` lists them all.
- `1`–`9` answers a waiting agent's numbered menu straight from the dashboard. `⏎` attaches only to a live agent and runs a new one otherwise. The worktree list is as wide as the longest branch (24–36 columns).
- New look and feel: a Canopy theme (leaf-green on dark) is the default, with `canopy-light`, `catppuccin`, `tokyo-night`, `gruvbox` and `nord`. `t` previews and switches themes at runtime and saves the choice; `github-dark` and `light` still work as aliases. Canopy paints the theme's background (set `terminal_background` to keep yours). Every theme meets 4.5:1 text contrast, and `NO_COLOR` gets reverse-video selection and bold keys instead of colour.
- Command palette: `ctrl+p` or `:` searches every action, shows its key, and says why one doesn't apply. Keys that don't apply now say why in the footer instead of doing nothing.
- `?` is now a short guide that fits one screen: the state symbols and the core keys (`canopy --help` lists every key). The first-run setup is a single screen asking which agent to run, prefilled with the first of `claude`, `codex`, `aider` or `gemini` it finds; the theme defaults and `t` changes it.
- `o` opens the selected worktree in your editor from the dashboard (`e` still opens the diff file at the change). The editor comes from the new `editor` setting, then `$VISUAL`, `$EDITOR`, `nvim`, `vi`; `editor_mode` can open it in a tmux window or split instead of suspending Canopy.
- `w` jumps to the next waiting agent and `J`/`K` scroll the agent output. The waiting icon is now `▲`.
- Fixed: the status bar wrapped on terminals narrower than about 130 columns and pushed the top of the screen off. Layout now fits any size from 44×10; below 60 columns `tab` switches between the list and the output.
- Fixed: an agent that had already exited when Canopy started showed no output; its last output is shown now. Messages such as errors clear after a few seconds instead of staying in the status bar.
- Changed: during the 5-second delete countdown only `u` and `esc` undo; other keys work as usual, and `q` asks twice.
- Agent output colours now follow the theme by default (`output_colors: "adaptive"`); `preserve` keeps them as the agent printed them.
- New `reduce_motion` setting (or `CANOPY_REDUCE_MOTION=1`) turns off spinners and cursor blink.
- `canopy --help` no longer describes Canopy as a Claude Code tool: it runs any terminal coding agent.

## 0.7.0 (2026-04-13)

- Pressing `e` in the diff view opens the file at the changed line in VS Code (`code`, `code-insiders`, `codium`) or Cursor when `EDITOR` names one of them. Terminal editors such as vim and nvim work as before. (#29)

## 0.6.2 (2026-04-10)

- Fixed: low contrast in themes, especially `light`, and unclear selected rows. New `output_colors` setting: `preserve` keeps the agent's ANSI colours, `plain` strips them, `adaptive` remaps them into the theme palette (the default for `light`). (#28)

## 0.6.1 (2026-04-10)

- Fixed: attaching to an agent (`a`) from inside an existing tmux session. (#25)
- Fixed: running `canopy` inside one of its own agent sessions reconnected to itself and drew a recursive UI. It now exits with a message instead. (#26)
- Fixed: the diff view's file list and patch title wrapped and broke the layout when crowded; they're now truncated. (#27)
- Fixed: the worktree list broke its borders with many worktrees. It now scrolls, follows the cursor, and supports the mouse wheel. (#24)

## 0.6.0 (2026-03-27)

- New `tmux_prefix` setting gives Canopy's tmux sessions their own prefix key (for example `C-Space`), so you don't need a double prefix when Canopy runs inside tmux. The help overlay (`?`) shows it. (#23)
- The diff view lists untracked files, shows their full content as additions, and shows a `[N/M]` position when the file list scrolls. (#22)

## 0.5.0 (2026-03-24)

- `canopy --version` includes the commit hash, so a stale binary is easy to spot. (#17)
- Fixed: agent sessions and the main worktree were sometimes not found when Canopy started from a linked worktree. (#16)
- Fixed: opening a file from the diff view with `e` in nvim now opens it reliably, from the worktree's directory, after closing Canopy's float. (#15, #18, #19)

Versions before 0.5.0 are listed on the [releases page](https://github.com/isacssw/canopy/releases).
