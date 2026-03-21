# MediPlan — Claude Code Guidelines

## Git Workflow

### Branches
- Always branch from `main` before starting any work
- Never commit directly to `main`
- Branch naming: `feat/`, `fix/`, `chore/`, `docs/` prefix + short description (e.g., `feat/medication-dashboard`)

### Issues
- Feature work requires a corresponding issue before starting development
- Chores and minor fixes (typos, config tweaks) do not require an issue
- Reference the issue number in the PR description

### Commit Messages
Use **gitmoji + conventional commits** format:

```text
<emoji> <type>: <short description>

[optional body]
```

Common mappings:
| Emoji | Type | When |
|---|---|---|
| ✨ | feat | New feature |
| 🐛 | fix | Bug fix |
| 🔧 | chore | Maintenance, config, dependencies |
| 📝 | docs | Documentation only |
| ♻️ | refactor | Code restructure, no behavior change |
| ✅ | test | Adding or fixing tests |
| 💄 | style | UI / formatting changes |
| 🔒 | security | Security fix |
| 🚀 | release | Release / deployment |

Example: `✨ feat: add medication dashboard with days-remaining display`

### Pull Requests
- All merges to `main` must go through a PR — never merge locally
- PRs require human approval before merging
- Claude must not merge PRs autonomously
- PR title should follow the same gitmoji + conventional commit format

### Branch Cleanup

After a PR is merged, always delete the branch both locally and on the remote:

```bash
git branch -d <branch-name>
git push origin --delete <branch-name>
```

## Project Context
See `SPEC.md` for the full product specification and agreed tech stack.
