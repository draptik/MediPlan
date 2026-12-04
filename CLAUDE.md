# MediPlan — Claude Code Guidelines

## Project Context

See `SPEC.md` for the full product specification and agreed tech stack, and
`DEVELOPMENT.md` for setup, running checks locally, and the release/deployment
process.

## Non-negotiables

- Never commit directly to `main` — always branch first.
- All merges to `main` go through a squash-merged PR (`gh pr merge <n> --squash
  --delete-branch`) — never a regular merge commit, and never merged locally.
- Claude must not merge a PR on its own initiative — only when the user explicitly
  asks for that PR to be merged in the current conversation. Asking to ship a
  branch (or typing `/ship-pr`) counts: the `ship-pr` skill pushes, opens the PR
  and merges once CI is green.

These are enforced by a `PreToolUse` hook (`.claude/hooks/git-workflow-enforce.sh`) and a
`commit-msg` lefthook check, not just convention.

For branch naming, issue requirements, commit message format, opening PRs, and branch
cleanup, use the `git-workflow` skill.
