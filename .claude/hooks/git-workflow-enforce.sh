#!/usr/bin/env bash
# PreToolUse hook (matcher: Bash) enforcing MediPlan's git workflow invariants
# from CLAUDE.md / the git-workflow skill:
#   1. never commit directly to main
#   2. never push to main
#   3. gh pr merge must be --squash --delete-branch
#   4. no Co-Authored-By: Claude / Claude-Session trailers in commits
#
# Fails open (exit 0, no output) on any internal error — a broken hook must
# never wedge the session.

set -u

deny() {
  local reason="$1"
  jq -n --arg reason "$reason" \
    '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: $reason}}'
  exit 0
}

command -v jq >/dev/null 2>&1 || exit 0

input="$(cat)"
command_str="$(printf '%s' "$input" | jq -r '.tool_input.command // empty' 2>/dev/null)"
[ -z "$command_str" ] && exit 0

project_dir="${CLAUDE_PROJECT_DIR:-$PWD}"
branch="$(git -C "$project_dir" rev-parse --abbrev-ref HEAD 2>/dev/null)" || exit 0

# Rule 4: attribution trailers, checked first regardless of branch.
if printf '%s' "$command_str" | grep -Eq 'Co-Authored-By:[[:space:]]*Claude|Claude-Session:'; then
  if printf '%s' "$command_str" | grep -Eq '(^|[;&|]|[[:space:]])git[[:space:]]+commit([[:space:]]|$)'; then
    deny "This repo forbids Claude attribution trailers (Co-Authored-By: Claude / Claude-Session) in commits — see the git-workflow skill."
  fi
fi

# Rule 1: commit directly on main.
if [ "$branch" = "main" ] && printf '%s' "$command_str" | grep -Eq '(^|[;&|]|[[:space:]])git[[:space:]]+commit([[:space:]]|$)'; then
  deny "Never commit directly to main — branch first (git checkout -b feat/...); see the git-workflow skill."
fi

# Rule 2: push to main. Evaluated per command segment (splitting on ; & |) so
# that a version-tag token elsewhere in a compound command (e.g.
# `git push origin main; echo v1.2.3`) can't exempt an unrelated push to main.
# A tag push (e.g. `git push origin v1.2.3`, used by the cut-release skill
# from main) must keep working, so exempt a push segment that itself contains
# a version-tag-looking token.
push_segments="$(printf '%s' "$command_str" | sed -E 's/[;&|]+/\n/g' | grep -E '(^|[[:space:]])git[[:space:]]+push([[:space:]]|$)' || true)"
if [ -n "$push_segments" ]; then
  while IFS= read -r seg; do
    [ -z "$seg" ] && continue
    if printf '%s' "$seg" | grep -Eq '\bv[0-9]+\.[0-9]+\.[0-9]+'; then
      continue
    fi
    # "main" as a whole space-delimited argument, not a substring of a longer
    # ref name like "fix/update-main-readme".
    if printf '%s' "$seg" | grep -Eq '(^|[[:space:]])main([[:space:]]|$)'; then
      deny "Never push directly to main — open a PR instead; see the git-workflow skill."
    fi
    if [ "$branch" = "main" ]; then
      # Bare `git push` / `git push origin` while HEAD is main pushes main.
      deny "Never push directly to main — open a PR instead; see the git-workflow skill."
    fi
  done <<< "$push_segments"
fi

# Rule 3: gh pr merge must be --squash --delete-branch.
if printf '%s' "$command_str" | grep -Eq '(^|[;&|]|[[:space:]])gh[[:space:]]+pr[[:space:]]+merge([[:space:]]|$)'; then
  if ! printf '%s' "$command_str" | grep -q -- '--squash' || ! printf '%s' "$command_str" | grep -q -- '--delete-branch'; then
    deny "PR merges must use 'gh pr merge <n> --squash --delete-branch' — see the git-workflow skill."
  fi
fi

exit 0
