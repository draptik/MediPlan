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

# git_subcommand SEGMENT: prints the subcommand token following a `git`
# invocation, skipping over global options (including ones that take a
# separate value, e.g. `-C <path>`) so that e.g. `git -C /repo commit` is
# still recognized as a commit. Prints nothing if no `git` token is found.
git_subcommand() {
  local -a tok
  read -ra tok <<< "$1"
  local n=${#tok[@]} i j t
  for ((i = 0; i < n; i++)); do
    if [ "${tok[$i]}" = "git" ]; then
      j=$((i + 1))
      while [ "$j" -lt "$n" ]; do
        t="${tok[$j]}"
        case "$t" in
          -c | -C | --git-dir | --work-tree | --namespace | --super-prefix | --exec-path)
            j=$((j + 2)) ;;
          -*)
            j=$((j + 1)) ;;
          *)
            printf '%s\n' "$t"
            return 0
            ;;
        esac
      done
    fi
  done
}

# gh_subcommand2 SEGMENT: prints "<command> <subcommand>" (e.g. "pr merge")
# following a `gh` invocation, skipping over global options — including ones
# that take a separate value (e.g. `--repo owner/repo`) — so that e.g.
# `gh --repo owner/repo pr merge 5` is still recognized. Prints nothing if no
# `gh <command> <subcommand>` is found.
gh_subcommand2() {
  local -a tok
  read -ra tok <<< "$1"
  local n=${#tok[@]} i j t sub1 sub2
  for ((i = 0; i < n; i++)); do
    if [ "${tok[$i]}" = "gh" ]; then
      j=$((i + 1))
      sub1=""
      sub2=""
      while [ "$j" -lt "$n" ]; do
        t="${tok[$j]}"
        case "$t" in
          -R | --repo | --hostname)
            j=$((j + 2)) ;;
          -*)
            j=$((j + 1)) ;;
          *)
            if [ -z "$sub1" ]; then
              sub1="$t"
              j=$((j + 1))
            else
              sub2="$t"
              j=$((j + 1))
              break
            fi
            ;;
        esac
      done
      if [ -n "$sub1" ] && [ -n "$sub2" ]; then
        printf '%s %s\n' "$sub1" "$sub2"
        return 0
      fi
    fi
  done
}

segments="$(printf '%s' "$command_str" | sed -E 's/[;&|]+/\n/g')"

while IFS= read -r seg; do
  [ -z "$seg" ] && continue
  sub="$(git_subcommand "$seg")"

  # Rule 4: attribution trailers on a commit.
  if [ "$sub" = "commit" ] && printf '%s' "$seg" | grep -Eq 'Co-Authored-By:[[:space:]]*Claude|Claude-Session:'; then
    deny "This repo forbids Claude attribution trailers (Co-Authored-By: Claude / Claude-Session) in commits — see the git-workflow skill."
  fi

  # Rule 1: commit directly on main.
  if [ "$sub" = "commit" ] && [ "$branch" = "main" ]; then
    deny "Never commit directly to main — branch first (git checkout -b feat/...); see the git-workflow skill."
  fi

  # Rule 2: push to main. A tag push (e.g. `git push origin v1.2.3`, used by
  # the cut-release skill from main) must keep working, so exempt a push
  # segment that itself contains a version-tag-looking token.
  if [ "$sub" = "push" ]; then
    if printf '%s' "$seg" | grep -Eq '\bv[0-9]+\.[0-9]+\.[0-9]+'; then
      :
    # "main" as a whole ref token: bounded by start/end, whitespace, `:`,
    # `/`, or a quote — not a substring of a longer ref like
    # "fix/update-main-readme".
    elif printf '%s' "$seg" | grep -Eq '(^|[[:space:]:/'"'"'"])main([[:space:]:/'"'"'"]|$)'; then
      deny "Never push directly to main — open a PR instead; see the git-workflow skill."
    elif [ "$branch" = "main" ]; then
      # Bare `git push` / `git push origin` while HEAD is main pushes main.
      deny "Never push directly to main — open a PR instead; see the git-workflow skill."
    fi
  fi

  # Rule 3: gh pr merge must be --squash --delete-branch.
  ghsub="$(gh_subcommand2 "$seg")"
  if [ "$ghsub" = "pr merge" ]; then
    if ! printf '%s' "$seg" | grep -q -- '--squash' || ! printf '%s' "$seg" | grep -q -- '--delete-branch'; then
      deny "PR merges must use 'gh pr merge <n> --squash --delete-branch' — see the git-workflow skill."
    fi
  fi
done <<< "$segments"

exit 0
