<!--
Read CONTRIBUTING.md first. One problem per PR.
The title becomes the commit on main, so it must be a Conventional Commit:
type(scope): subject, lowercase, no trailing period, 72 characters at most,
such as "fix(agent): detect codex approval prompt".
Types: feat, fix, perf, refactor, docs, test, build, ci, chore, revert.
Branch: type/short-kebab-description, such as fix/codex-approval-prompt.
-->

## Problem

<!-- What's wrong or missing, in a sentence or two. For a bug: what you expected, what happened, how to reproduce it. -->

## Change

<!-- How this fixes it. Link the issue if there is one. -->

## Verification

<!-- The tests you added or ran and what you checked by hand (agent used, OS, tmux version), with what you saw.
"Tests pass" alone isn't enough. Say what you couldn't check. For UI changes, upload before/after screenshots here. -->

- [ ] `make check test` passes
- [ ] A bug fix has a test that fails without it
- [ ] README updated if a user would notice the change, and a `CHANGELOG.md` line for a feat or fix
- [ ] No tokens, private repo names or personal paths in code, tests, fixtures or screenshots

<!-- If a coding agent did the work, end with the agent and model. -->
