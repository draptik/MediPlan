#!/usr/bin/env bash
# lefthook commit-msg check: enforce MediPlan's gitmoji + conventional commit
# format (see the git-workflow skill / CLAUDE.md) on every commit, including
# ones made outside Claude's Bash tool (git-workflow-enforce.sh only catches those).
set -euo pipefail

msg_file="$1"
subject="$(sed -n '1p' "$msg_file")"

# Skip merge/revert/fixup/squash commits — not subject to the format.
case "$subject" in
  Merge\ * | Revert\ * | fixup!\ * | squash!\ *)
    exit 0
    ;;
esac

types="feat|fix|chore|docs|refactor|perf|test|style|security|ci|release"

if ! printf '%s' "$subject" | grep -Eq "^[^[:space:]]+ (${types}): .+"; then
  cat >&2 <<EOF
Commit message does not match MediPlan's format: <emoji> <type>: <description>

  Got: ${subject}

Expected, e.g.: ✨ feat: add medication dashboard with days-remaining display

| Emoji | Type     | When                                |
|-------|----------|--------------------------------------|
| ✨    | feat     | New feature                          |
| 🐛    | fix      | Bug fix                              |
| 🔧    | chore    | Maintenance, config, dependencies    |
| 📝    | docs     | Documentation only                   |
| ♻️    | refactor | Code restructure, no behavior change |
| ⚡️    | perf     | Performance improvement              |
| ✅    | test     | Adding or fixing tests               |
| 💄    | style    | UI / formatting changes              |
| 🔒    | security | Security fix                         |
| 👷    | ci       | CI/CD pipeline changes               |
| 🚀    | release  | Release / deployment                 |

See the git-workflow skill for details.
EOF
  exit 1
fi

if grep -Eiq 'Co-Authored-By:[[:space:]]*Claude|Claude-Session:' "$msg_file"; then
  echo "Commit message must not include a Claude attribution trailer (Co-Authored-By: Claude / Claude-Session) — see the git-workflow skill." >&2
  exit 1
fi

exit 0
