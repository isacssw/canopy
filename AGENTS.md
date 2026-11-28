# AGENTS.md

Canopy is a Go terminal UI (Bubble Tea, Lip Gloss) that runs one coding agent per git worktree, each in its own
tmux session, and shows them all in one view. It is agent-agnostic: Claude Code and Codex have prompt detection,
any other agent relies on `idle_timeout_secs`. Rules a tool checks are left out here; `make check` and CI tell you.
Humans: [CONTRIBUTING.md](CONTRIBUTING.md).

## Commands

- `make check`: `go mod tidy -diff`, `go vet`, `golangci-lint run` (use the version pinned in `ci.yml`). About 3 s
  cold, under 1 s warm.
- `make test`: `go test -race ./...`. About 6 s cold, 2 s warm; touches no real tmux server, repo or `~/.config`.
- `make run` runs the TUI from source; `make build` writes `./canopy`.
- Before a PR: `make check test`. CI also runs `goreleaser check`, gitleaks, govulncheck and the `title` check.

## Layers

- `cmd/canopy`: flags, `--help`, the `status` subcommand, the nested-session guard and wiring. Keep it thin.
- `internal/agent`: tmux sessions and agent state. All tmux calls go through `tmuxRun`/`tmuxOutput`; the only
  other tmux call is attaching, in `internal/ui/model_actions.go`. `detectStatus` is pure: change it only with a
  test for the pane text it should or shouldn't match.
- `internal/worktree`: git worktree create, list, delete and diff. `internal/config`: `~/.config/canopy/config.json`.
- `internal/status`: the JSON printed by `canopy status`. It's a public contract (canopy.nvim and scripts read it):
  don't rename or remove fields.
- `internal/ui`: the Bubble Tea model (`model.go`), rendering (`model_view.go`), side effects
  (`model_actions.go`), diff view, setup wizard and themes. Seams for tests are package-level func variables, like
  `currentTmuxSocketPath`.

## Rules the tools don't check

- Test what a user sees (a status, a command's arguments, a rendered view), not the source text.
- Tests never touch the user's tmux server, real repos or `~/.config`: use `t.TempDir()` and placeholders like
  `/tmp/project` and `feat/example`. No sleeps or wall-clock timing in tests.
- A keybind change updates the README table, the `?` overlay and `--help` in `cmd/canopy/main.go`.
- A change a user would notice updates `README.md` (the `title` check enforces the `CHANGELOG.md` line).

## PRs

- One problem per PR. Title `type(scope): subject` and branch `type/short-name`, see CONTRIBUTING.md.
  A `feat` or `fix` adds a line under `## Unreleased` in `CHANGELOG.md`. Say which agent and model did the work.

## Never

- Never push to `main`, merge, force-push, tag, publish a release or change repository settings.
- Never commit tokens, real home paths or repo names, or pane captures with personal data.
- Never add a dependency, or weaken a lint rule, check or test to get green, without the maintainer asking.
