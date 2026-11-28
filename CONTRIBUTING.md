# Contributing to Canopy

Thanks for trying Canopy. It has one maintainer, so review time is the bottleneck. The rules below keep reviews manageable.

Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md). Security problems go to [SECURITY.md](SECURITY.md), never to a public issue.

## Reporting a problem

Search open and closed issues first. Then open a **Bug report**, one problem per issue, with your OS, `tmux -V`, `canopy --version`, the agent you run, and steps to reproduce. Before pasting pane output or config, remove tokens, private repository names and paths you don't want public.

Ideas go in a **Feature request**. Describe the problem you have, not only the solution. For a large or breaking change, open an issue and agree on the approach before writing code; a big PR nobody asked for may be closed.

## Rules for a PR

### One problem per PR

Fix or add one thing, with everything it needs: code, tests, docs, and a `CHANGELOG.md` line if a user would notice. Cleanups, refactors and a second fix go in their own PRs.

### Test it

- A bug fix comes with a test that fails without the fix. Coverage percentages don't matter; the regression test does.
- Test what a user sees: a status, a command's arguments, what a view renders. Not the source text.
- Tests never touch your real tmux server, real repos or `~/.config`. Use `t.TempDir()` and placeholders such as `/tmp/project` and `feat/example`. No sleeps or wall-clock timing.
- Status detection (`internal/agent`): add the pane text that should or shouldn't count as waiting as a test case.

### Show that it works

Say how you found the bug, how you checked the fix, and what you saw. "Tests pass" on its own isn't evidence. For a UI change, upload a before and after screenshot or recording to the PR description (don't commit it, and don't show private repos).

If a coding agent wrote the change, say which one and which model. That's fine; it just helps review.

## Development setup

You need Go (the version in `go.mod`), git and tmux. For `make check`, install the [golangci-lint](https://golangci-lint.run) version pinned in `.github/workflows/ci.yml`.

```sh
git clone https://github.com/isacssw/canopy.git
cd canopy
make run      # run the TUI from source
make check    # go mod tidy -diff, go vet, golangci-lint
make test     # go test -race ./...
make build    # writes ./canopy
```

Run `make check test` before opening a PR. [AGENTS.md](AGENTS.md) has the package layout and the rules for coding agents; they apply to people too.

## How a PR gets in

1. Fork the repository and branch off `main`, with a branch name that follows [Naming](#naming).
2. Open a PR with a [valid title](#naming) and fill in the template.
3. CI must pass: `build` (tidy, GoReleaser config check, build, `go test -race`, vet, lint), `security` (gitleaks and govulncheck) and `title`. A first-time contributor's run waits for the maintainer to approve it.
4. The maintainer reviews it ([CODEOWNERS](.github/CODEOWNERS) requests the review automatically).
5. It lands as one squash commit whose message is the PR title, and the branch is deleted.

## Naming

Squash merging makes the PR title the commit on `main` and the line in the release notes, so the title is what matters most.

### PR titles

A [Conventional Commit](https://www.conventionalcommits.org) header, `type(scope): subject`, for example `fix(agent): detect codex approval prompt`.

- Types: `feat`, `fix`, `perf`, `refactor`, `docs`, `test`, `build`, `ci`, `chore`, `revert`.
- Subject: starts lowercase, no trailing period, 72 characters at most.
- Scope is optional: the part it touches, such as `agent`, `ui`, `worktree`, `config`, `status`, `cli`, `install`, `release`, `deps`.
- A `feat` or `fix` adds a line under `## Unreleased` in `CHANGELOG.md`, written for users.

The `title` check enforces all of this and says what to fix; fixing a title needs no new push.

### Branch names and commits

Branches are `type/short-kebab-description` with the same types, such as `fix/codex-approval-prompt`; tools keep their own (`dependabot/…`). Commits on a branch can use the title format too, but only the PR title is checked, because commits are squashed into it.

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
