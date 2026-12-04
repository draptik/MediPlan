#!/usr/bin/env bash
# Push the branch, open a PR, wait for CI, squash-merge, clean up (run with --help).

set -euo pipefail
# Keep set -e inside $(...) too, e.g. pr=$(create_pr) must stop on a rejected body.
shopt -s inherit_errexit

script_dir=$(cd "$(dirname "$0")" && pwd)

usage() {
  cat <<'EOF'
Usage:
  git add <files>   # stage exactly what you want committed
  scripts/ship-pr.sh "<gitmoji + conventional commit/PR title>"

  scripts/ship-pr.sh --yes --body-file <file> ["<title>"]
    Non-interactive (used by the `ship-pr` skill): never commits, takes the PR
    body from <file>, skips confirm prompts. The title defaults to the commit
    subject when the branch has exactly one commit. If the PR already exists,
    <file> replaces its body.

The script waits for every check to pass before it runs
`gh pr merge --squash --delete-branch` (never --admin), and the protect-main
ruleset refuses the merge unless the required checks passed, so it never
merges on red. Re-running resumes from whichever step is next.
EOF
}

yes=false
body_file=""
title=""
while [ $# -gt 0 ]; do
  case "$1" in
    -h | --help)
      usage
      exit 0
      ;;
    --yes) yes=true ;;
    --body-file)
      body_file=${2:-}
      shift
      ;;
    -*)
      echo "Error: unknown option: $1" >&2
      exit 1
      ;;
    *) title=$1 ;;
  esac
  shift
done

branch=$(git branch --show-current)
if [ "$branch" = "main" ]; then
  echo "Error: never commit directly to main — create a branch first (see the git-workflow skill)" >&2
  exit 1
fi

case "$branch" in
  feat/* | fix/* | chore/* | docs/* | ci/* | renovate/*) ;;
  *)
    echo "Error: branch '$branch' needs a feat/, fix/, chore/, docs/, ci/ or renovate/ prefix" >&2
    exit 1
    ;;
esac

confirm() {
  $yes && return 0
  local answer
  read -r -p "$1 [y/N] " answer
  [ "$answer" = "y" ] || [ "$answer" = "Y" ]
}

# The PR title becomes the squash commit on main, so it must pass the same
# check as any commit message (scripts/commit-msg-lint.sh, run by lefthook).
check_title() {
  local tmp
  tmp=$(mktemp)
  printf '%s\n' "$1" >"$tmp"
  if ! "$script_dir/commit-msg-lint.sh" "$tmp"; then
    rm -f "$tmp"
    exit 1
  fi
  rm -f "$tmp"
}

commit_if_needed() {
  git fetch origin main -q
  if [ -n "$(git diff --cached --name-only)" ]; then
    if $yes; then
      echo "Error: staged changes — --yes never commits; commit them first" >&2
      exit 1
    fi
    [ -n "$title" ] || {
      echo "Error: a title is required to commit staged changes" >&2
      exit 1
    }
    echo "== Staged changes =="
    git diff --cached --stat
    echo ""
    confirm "Commit with message \"$title\"?" || {
      echo "Aborted."
      exit 1
    }
    git commit -m "$title"
  elif [ -n "$(git status --short --untracked-files=no)" ]; then
    echo "Error: there are unstaged changes — commit or stash them first" >&2
    git status --short --untracked-files=no
    exit 1
  elif [ -z "$(git log origin/main..HEAD --oneline 2>/dev/null)" ]; then
    echo "Error: nothing staged and no commits ahead of origin/main — nothing to ship" >&2
    exit 1
  else
    echo "Nothing staged — branch already has commits, continuing."
  fi
}

default_title() {
  if [ -z "$title" ]; then
    if [ "$(git rev-list --count origin/main..HEAD)" = "1" ]; then
      title=$(git log -1 --format=%s)
    else
      echo "Error: branch has several commits — pass a PR title" >&2
      exit 1
    fi
  fi
  check_title "$title"
}

push_branch() {
  git push -q -u origin "$branch"
}

pr_number_for_branch() {
  gh pr list --head "$branch" --state open --json number --jq '.[0].number // empty'
}

read_body() {
  if [ -n "$body_file" ]; then
    cat "$body_file"
    return
  fi
  if $yes; then
    echo "Error: --yes needs --body-file to open a PR" >&2
    exit 1
  fi
  local tmp
  tmp=$(mktemp)
  cat >"$tmp" <<'EOF'
# Write the PR Summary below this line, then save and exit.
# Summary section only — NEVER add a "Test plan" section or a
# "Generated with Claude Code" footer. Lines starting with '# ' are stripped.
#
## Summary
-
EOF
  "${EDITOR:-vi}" "$tmp" >/dev/tty </dev/tty
  { grep -v '^# ' "$tmp" || true; } | { grep -v '^#$' || true; } | sed -e '/./,$!d' -e '$ { /^$/d }'
  rm -f "$tmp"
}

# Prints only the PR number on stdout; everything else goes to stderr.
create_pr() {
  local existing
  existing=$(pr_number_for_branch)
  if [ -n "$existing" ]; then
    echo "PR #$existing already open for $branch." >&2
    # A given body replaces the existing one, so a re-run can correct it.
    if [ -n "$body_file" ]; then
      "$script_dir/check-pr-body.sh" <"$body_file"
      gh pr edit "$existing" --body-file "$body_file" >&2
    fi
    echo "$existing"
    return
  fi

  default_title
  local body
  body=$(read_body)
  if [ -z "$(echo "$body" | tr -d '[:space:]')" ]; then
    echo "Error: PR body is empty — aborting" >&2
    exit 1
  fi
  printf '%s' "$body" | "$script_dir/check-pr-body.sh"

  gh pr create --title "$title" --body "$body" >&2
  pr_number_for_branch
}

watch_ci() {
  local pr=$1 out
  echo ""
  echo "== Watching CI for PR #$pr =="
  # Checks take a few seconds to register after a push.
  for _ in $(seq 1 12); do
    out=$(gh pr checks "$pr" 2>&1 || true)
    [[ $out == *"no checks reported"* ]] || break
    sleep 5
  done
  if ! gh pr checks "$pr" --watch --fail-fast; then
    echo "" >&2
    echo "Error: CI failed on PR #$pr — not merged. Fix and re-run." >&2
    exit 1
  fi
}

# The repo has auto-merge disabled, so merge directly once CI is green. No
# --admin: GitHub still refuses if a required check hasn't passed.
merge_pr() {
  local pr=$1 state
  confirm "CI is green. Squash-merge PR #$pr?" || {
    echo "Left open — merge with: gh pr merge $pr --squash --delete-branch"
    exit 0
  }
  state=$(gh pr view "$pr" --json state --jq .state)
  if [ "$state" != "MERGED" ]; then
    gh pr merge "$pr" --squash --delete-branch
  fi
  for _ in $(seq 1 12); do
    state=$(gh pr view "$pr" --json state --jq .state)
    [ "$state" = "MERGED" ] && return 0
    sleep 5
  done
  echo "Error: PR #$pr is $state, not MERGED — skipping cleanup." >&2
  exit 1
}

# `gh pr merge --delete-branch` usually switches to main and deletes the local
# branch already; this finishes the job whatever state it left.
cleanup() {
  git checkout -q main
  git pull -q
  git fetch -q --prune
  if git show-ref --verify --quiet "refs/heads/$branch"; then
    git branch -D "$branch"
  fi
  echo "Merged and cleaned up local branch '$branch'."
}

# Reject a bad explicit title before anything is pushed. (A defaulted title is
# a commit subject, which lefthook's commit-msg check has already passed.)
[ -z "$title" ] || check_title "$title"
commit_if_needed
push_branch
pr=$(create_pr)
[ -n "$pr" ] || {
  echo "Error: could not determine PR number" >&2
  exit 1
}
watch_ci "$pr"
merge_pr "$pr"
cleanup
