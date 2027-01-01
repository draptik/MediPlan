# Development Setup

## Prerequisites

### Go

Install Go 1.27.4 or later (the version in `go.mod`). On Arch Linux:

```bash
sudo pacman -S go
```

Or download from <https://go.dev/dl/>

Verify:

```bash
go version
```

### mise

Install [mise](https://mise.jdx.dev) to manage project-local tools (golangci-lint, govulncheck, git-cliff, …):

```bash
# Arch Linux
sudo pacman -S mise

# Or via the installer
curl https://mise.run | sh
```

Verify:

```bash
mise --version
```

Activate mise in your shell (add to `~/.zshrc` or `~/.bashrc`):

```bash
eval "$(mise activate zsh)"   # zsh
eval "$(mise activate bash)"  # bash
```

After cloning, run `mise install` once (see [Git hooks](#git-hooks) below) to install all project tools.

Tool versions are pinned in `mise.toml` to match CI exactly. **Do not install golangci-lint via `go install`** — see [note below](#note-go-tool-and-golangci-lint).

### Go tools

Install lefthook (git hook manager), golang-migrate (database migrations), and sqlc (SQL code generation):

```bash
go install github.com/evilmartians/lefthook@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

Binaries are installed to `~/go/bin`. Ensure it is on your `$PATH`:

```bash
# Add to ~/.bashrc or ~/.zshrc
export PATH="$PATH:$(go env GOPATH)/bin"
```

Verify:

```bash
lefthook version
migrate --version
sqlc version
```

#### Note: `go tool` and golangci-lint

Go 1.24 introduced a `tool` directive in `go.mod` that pins CLI tool versions alongside the module — the equivalent of `devDependencies` in `package.json`. Running `go install tool` installs all pinned tools at their declared versions.

golangci-lint is intentionally excluded from this mechanism. It vendors its own dependency tree to guarantee reproducible lint results regardless of the host module's dependencies. Installing it via `go get -tool` would merge its dependencies into `go.sum`, which can cause version conflicts and produce a binary that behaves differently from the official release. The golangci-lint maintainers [explicitly recommend against `go install`](https://golangci-lint.run/welcome/install/) for this reason.

mise installs the official pre-built binary directly, so the version in `mise.toml` is guaranteed to match CI.

### markdownlint-cli2

markdownlint-cli2 is pinned in `package.json` (like ESLint) and installed by `npm install`; the pre-commit hook and CI both run `node_modules/.bin/markdownlint-cli2`. No global install is needed.

## Git hooks

After cloning the repo, install project tools and git hooks:

```bash
mise install
npm install      # markdownlint-cli2 and ESLint for the pre-commit hooks
lefthook install
```

This sets up a pre-commit hook that runs on every commit:

- `golangci-lint fmt` — auto-formats staged Go files (gofumpt + goimports) and re-stages them
- `go vet` — static analysis
- `golangci-lint run` — comprehensive linting **and** formatting checks (see `.golangci.yml`)
- `markdownlint-cli2` — markdown linting (see `.markdownlint-cli2.yaml`)
- `zizmor --offline` — GitHub Actions security lint, on staged workflow files
- `hadolint` — Dockerfile lint (see `.hadolint.yaml`)
- `trivy config` — Dockerfile misconfiguration scan (fails on HIGH/CRITICAL)

It also sets up a `commit-msg` hook (`scripts/commit-msg-lint.sh`) that rejects a commit
message not matching MediPlan's gitmoji + conventional commit format, or one carrying a
`Co-Authored-By: Claude` trailer — see the `git-workflow` skill for the full convention.

## Shipping a branch

`scripts/ship-pr.sh` pushes the current branch, opens the PR, waits for CI and
squash-merges once every check is green, then switches back to `main` and deletes
the branch. Stage your files and run it with the commit/PR title:

```bash
git add <files>
scripts/ship-pr.sh "🐛 fix: keep refill date when editing a medication"
```

It commits, opens `$EDITOR` for the PR summary (a `## Summary` section only; checked
by `scripts/check-pr-body.sh`) and asks before committing and before merging. It
never uses `--admin`, so the `protect-main` ruleset still blocks a merge on red CI.
Re-running resumes from the next step. In Claude Code, the `ship-pr` skill
(`/ship-pr`) runs the same script non-interactively on an already-committed branch.

## Gmail SMTP setup

MediPlan sends reminder emails via Gmail SMTP using an App Password.
Your regular Gmail password will not work — App Passwords are required.

**Prerequisites:** 2-Factor Authentication must be enabled on the Google account.

**Steps:**

1. Go to <https://myaccount.google.com> → Security → 2-Step Verification → **App passwords**
2. Enter a name (e.g. "MediPlan") and click **Create**
3. Copy the 16-character password Google shows (it is only displayed once)
4. In `.env`, set:

```bash
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=you@gmail.com
SMTP_PASS=xxxxxxxxxxxxxxxx   # 16 chars, no spaces
NOTIFY_EMAIL=you@gmail.com   # can be the same address
```

The sending address (`SMTP_USER`) and receiving address (`NOTIFY_EMAIL`) can be the same Gmail account.

## OIDC login (optional)

Set the `OIDC_*` variables from `.env.example` to offer a login through an OpenID Connect
provider next to the password login. An incomplete set stops the server at startup; when the
login is on, the log says `OIDC login is on`.

MediPlan needs this client at the provider, here for Authelia:

```yaml
- client_id: mediplan
  client_name: MediPlan
  client_secret: '<hash of OIDC_CLIENT_SECRET>'
  authorization_policy: one_factor
  require_pkce: true
  pkce_challenge_method: S256
  redirect_uris:
    - https://mediplan.example.org/login/oidc/callback # <APP_URL>/login/oidc/callback
  scopes: [openid, profile]
  token_endpoint_auth_method: client_secret_basic
```

When a login fails, the login page only says so; the reason is in the log, in a line starting
with `oidc login failed` or `oidc login refused`.

The tests in `internal/sso` run the whole login against a fake provider that behaves like
Authelia, so developing needs no real one.

## Running locally

Start PostgreSQL with host networking using the helper script:

```bash
./_start-db.sh
```

Then copy and adjust `.env` (use `localhost` instead of `db`):

```bash
cp .env.example .env
sed -i 's|@db:5432|@localhost:5432|' .env
```

Run the server (migrations run automatically on startup):

```bash
go run ./cmd/server
```

To stop and remove the database container:

```bash
docker rm -f mediplan-db
```

## Database

Migrations run automatically on server startup. To run them manually:

```bash
migrate -path migrations -database "$DATABASE_URL" up
```

To regenerate sqlc code after modifying queries in `db/queries/`:

```bash
sqlc generate
```

## Debug features

Set `DEBUG_MODE=true` in `.env` to enable a "Send reminder email" button on the dashboard. This triggers the reminder email immediately without waiting for the scheduled cron job. Never enable this in production.

## Health checks

Two unauthenticated JSON endpoints support container/service probing:

- `GET /healthz` — liveness. Always `200`, never touches the database. Use this for
  restart-on-hang probes (e.g. the Quadlet `HealthCmd` in `deploy/quadlets/mediplan-app.container`).
- `GET /readyz` — readiness. Pings PostgreSQL with a 2s timeout. `200` when reachable,
  `503` when not. Use this to gate traffic, not to trigger a restart — a transient DB
  blip shouldn't kill the app container.

Both include the build version:

```json
{"status":"ok","version":"1.4.0","database":"ok"}
```

## JS linting (ESLint)

ESLint v9 with flat config lints all `.js` files. It also runs automatically on staged `.js` files via the pre-commit hook.

Run manually:

```bash
npm run lint
```

## Browser tests (Playwright)

Browser tests cover client-side behaviour (currently: the dark/light mode toggle).
They run without a Go server — the test pages are built inline in the spec.

Install Node dependencies and Playwright's Chromium browser:

```bash
npm install
npx playwright install chromium
```

Run the tests:

```bash
npx playwright test
```

## Mutation testing

[Gremlins](https://gremlins.dev/) measures how good the tests actually are: it
introduces small changes ("mutants") into the source and re-runs the suite. A
mutant that no test catches ("lived") is a gap in the tests.

```bash
mise run mutation       # installs the pinned Gremlins and runs it
```

Or directly:

```bash
go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.8.0
go clean -testcache && gremlins unleash internal
```

Notes:

- The path argument (`internal`) is a **directory**, not a Go package pattern —
  Gremlins scans it recursively as `./internal/...`. Packages without covering
  tests (`internal/db`, `internal/cron`) show up as "not covered" and are
  skipped. To scope a run, use `--exclude-files '<regexp>'`.
- `go clean -testcache` matters: Gremlins derives each mutant's timeout from the
  baseline test run, so a *cached* (sub-second) baseline makes mutants spuriously
  time out. Clearing the cache gives a realistic baseline and stable results.
  `unleash.timeout-coefficient` in `.gremlins.yaml` adds further head-room.
- Tuning lives in `.gremlins.yaml`. `unleash.threshold.efficacy` is set to `95`, so a
  run (local or CI) exits non-zero if efficacy drops below that. All mutants are
  currently killed (100%); the gap leaves room for run-to-run variance.
  `unleash.threshold.mutant-coverage` stays `0` because parts of `internal/`
  have no unit tests by design.
- Mutation testing recompiles per mutant, so it is **not** part of the regular
  CI gate — it runs on demand and weekly via `.github/workflows/mutation.yml`.

### Seeing the results

The weekly/on-demand workflow (`.github/workflows/mutation.yml`) reports in three
ways:

- **Job summary** — an efficacy/coverage table plus the list of surviving
  mutants, shown on the run's summary page in the Actions tab.
- **Artifact** — the machine-readable `gremlins.json` is uploaded for download.
- **Red check + email** — if efficacy falls below the threshold the job fails,
  and GitHub emails on scheduled-workflow failures. (GitHub does *not* notify on
  green scheduled runs, so without the threshold a regression would go unseen.)

## CI

The same checks run automatically on GitHub Actions for every pull request targeting `main` and every push to `main`. See `.github/workflows/ci.yml`. Go tests run there with `-race -shuffle=on`; a shuffle failure prints its seed, so `go test -shuffle=<seed> ./...` reproduces the order. Every job in every workflow has a `timeout-minutes` limit, so a hung job fails instead of running for GitHub's 6-hour default.

golangci-lint, govulncheck, and Gremlins versions are pinned in `mise.toml`; CI installs them from there through `jdx/mise-action`. The Node.js major version for the Playwright job comes from `.node-version`.

### Workflow and image security

- **zizmor** lints `.github/workflows/` for Actions security issues (template injection,
  over-broad token permissions, persisted checkout credentials, cache poisoning,
  action pins whose version comment doesn't match). Pin comments name the exact
  release (`# v7.0.1`, not `# v7`) so the comment check doesn't flap whenever an
  upstream major tag moves ahead of Renovate. A deliberate exception is marked inline
  with `# zizmor: ignore[<audit>]` and a reason (see `coverage.yml`).
- **hadolint** and **trivy config** lint the `Dockerfile`. DL3018 (pin `apk`
  versions) is ignored in `.hadolint.yaml`; the base image is digest-pinned instead.
- **trivy image** scans the built image's Alpine packages in `publish.yml` *before*
  the push; a HIGH/CRITICAL vulnerability with a fix available blocks the release. Go
  dependencies are left to govulncheck.
- `.github/workflows/image-scan.yml` re-scans `ghcr.io/draptik/mediplan:latest`
  every Monday, because new CVEs are published after a release ships. A red run means
  it's time to cut a release on a fresh base image.

zizmor, hadolint, and trivy versions are pinned in `mise.toml`. CI installs them
from there through `jdx/mise-action`.

### Coverage badge

`.github/workflows/coverage.yml` runs on pushes to `main`, recomputes test coverage, and force-pushes a [shields.io endpoint](https://shields.io/badges/endpoint-badge) JSON (`coverage.json`) to the orphan `badges` branch. The README badge reads that file, so nothing is committed to `main` and `main` can require status checks. The `badges` branch only ever holds that one commit; don't base anything on it.

The badge is meant to reflect **unit-testable application logic**, so two infrastructure packages are filtered out of the coverage profile before the total is computed:

- `internal/db` — sqlc-generated query code plus the DB connection/migration setup (exercised via integration, not unit tests).
- `internal/cron` — the scheduler glue that registers a job with a third-party cron library and calls already-tested logic.

The DB-backed handlers and the `notify` SMTP/query wrappers are **not** excluded — they are untested-but-valuable and stay visible in the metric as honest debt. When adding a new package that is pure IO/glue or generated, extend the exclusion pattern (`grep -vE '/internal/(db|cron)/'`) in the workflow.

### When no workflows run at all

If you push a commit or tag and **no** run appears — and it's across *every* workflow, not just one — the cause is almost always account-level, not a workflow bug. Symptoms seen in practice:

- The ref updates on GitHub (the commit/tag is there), but `gh run list` shows nothing new.
- `gh api "repos/draptik/MediPlan/actions/runs?head_sha=<sha>"` returns no runs for that commit.
- 0 queued / 0 `in_progress` runs, and the repo's Actions are still `enabled` (`gh api repos/draptik/MediPlan/actions/permissions`).

Diagnose in this order:

1. **GitHub outage?** Check the Actions component at <https://www.githubstatus.com>. If degraded, wait it out.
2. **Account-level restriction?** The repo is public, so runs on standard GitHub-hosted
   runners don't use Actions minutes and a spending limit can't stop them. Check
   **Settings → Actions** in the repo and the account's notifications for a suspension
   or policy change.

If only *one* workflow fails to fire while others run, it's a workflow-specific issue instead — check that workflow's triggers and any `paths` / `paths-ignore` filters.

## Releasing

MediPlan uses **semantic versioning** (`MAJOR.MINOR.PATCH`). The publish pipeline is triggered by a semver git tag — nothing is pushed to GHCR on a plain merge to `main`.

**To cut a release:**

```bash
git tag v1.2.3
git push --tags
```

Or, for a release candidate first: `git tag v1.2.3-rc.1 && git push origin v1.2.3-rc.1` (see below).

This triggers `.github/workflows/publish.yml`, which builds the image and pushes four tags to GHCR. The tag is also baked into the binary itself via `-ldflags -X` (see `internal/version`) and shown in the page footer; a local `go build`/`go run` without that flag shows `dev`.

| Tag | Meaning |
|---|---|
| `ghcr.io/draptik/mediplan:1.2.3` | Exact version, immutable |
| `ghcr.io/draptik/mediplan:1.2` | Latest patch in the 1.2 series |
| `ghcr.io/draptik/mediplan:1` | Latest minor in the 1.x series |
| `ghcr.io/draptik/mediplan:latest` | Latest release overall |

Each pushed image also gets signed SLSA build provenance (`actions/attest`, stored on
GitHub). `deploy/README.md` shows how to check it with `gh attestation verify`.

**Release candidates:** for a risky or large change, tag `vX.Y.Z-rc.N` (e.g. `v1.6.0-rc.1`) instead of a plain `vX.Y.Z` first. This runs through the exact same `publish.yml` pipeline but pushes only the full-version GHCR tag (never `{{major}}.{{minor}}`, `{{major}}`, or `latest` — `docker/metadata-action`'s semver handling excludes prereleases from those automatically) and creates a **prerelease** GitHub release. Iterate `rc.1`, `rc.2`, ... as needed, then cut the final `vX.Y.Z` tag once validated.

**If a tag push didn't publish:** first confirm the run was never created and that Actions are working again (see [When no workflows run at all](#when-no-workflows-run-at-all)). Then re-fire it one of two ways:

- **Manual dispatch (preferred):** **Actions → Publish → Run workflow**, and select the `vX.Y.Z` tag in the "Use workflow from" dropdown. A dispatch runs the workflow file **from the selected ref**, so this only works for tags whose commit already contains the `workflow_dispatch` trigger. An older tag fails with *"Workflow does not exist or does not have a workflow_dispatch trigger in this tag."*
- **Move the tag:** re-pushing the *same* tag at the *same* commit is de-duped by GitHub and will **not** re-trigger. Point the tag at a new commit (usually current `main`, which also picks up anything merged since) and push a fresh event:

  ```bash
  git push origin :refs/tags/v1.2.3   # delete the remote tag
  git tag -d v1.2.3                    # delete the local tag
  git tag v1.2.3 <commit>             # recreate at a new commit
  git push origin v1.2.3              # fires a fresh push event
  ```

The guard step in `publish.yml` rejects branch refs, so the pipeline only ever runs against a real release tag.

**Version bump guide:**

| Change | Bump |
|---|---|
| Breaking change (schema migration requiring manual steps, changed env vars) | MAJOR |
| New feature, backwards-compatible | MINOR |
| Bug fix, style change, config tweak | PATCH |

## Changelog

Release notes are generated automatically by [git-cliff](https://git-cliff.org) on each tag push.
Commits are grouped by gitmoji type (Features, Bug Fixes, Style, etc.) and written as the body of the GitHub release.

Configuration lives in `cliff.toml`. To preview the changelog for the next release locally
(replace `vX.Y.Z` with the version you're about to tag):

```bash
GITHUB_TOKEN=$(gh auth token) git-cliff --unreleased --tag vX.Y.Z --strip header
```

`cliff.toml` fetches PR metadata from the GitHub API. The repo is public, so this works
without a token too, but unauthenticated requests are rate-limited (60 per hour); the
token avoids that. `--latest` would show the previous release instead of the upcoming one.

git-cliff is installed automatically via `mise install`. To pin it to a specific version:

```bash
mise use git-cliff@2.12.0
```

This updates `mise.toml` in the project root.

Renovate is configured (`renovate.json`) to prefix its commits and PR titles with
`🔧 chore(renovate):`, matching the gitmoji convention. This ensures dependency-update commits
are picked up by the `^🔧` parser in `cliff.toml` and appear under **Maintenance** in
the changelog instead of being dropped.

## Deployment: upgrading PostgreSQL major version

A new Postgres major version cannot read a data directory written by the old one, so a
major upgrade (e.g. 18 → 19) needs a dump and restore.

**Watch out — the new image refuses to start next to old data.** Since Postgres 18 the
official image keeps its data in a versioned subdirectory:
`PGDATA=/var/lib/postgresql/<major>/docker`. The quadlet mounts the volume at
`/var/lib/postgresql`, so a new major version looks in its own, empty subdirectory (e.g.
`19/docker`). Before initialising it, the entrypoint checks for other
`/var/lib/postgresql/*/docker` directories and, if it finds one (e.g. `18/docker`), exits with
`Error: in 18+, these Docker images are configured to store database data in a format which
is compatible with "pg_ctlcluster"`. Dump the data *before* switching the image, then move the
old directory aside so the new version can initialise — the procedure below does both and
keeps the old data on the volume as a fallback.

**Important:** the quadlet volume must mount to `/var/lib/postgresql` (not
`/var/lib/postgresql/data`). Postgres 18+ will not start if the mount point is the `data`
subdirectory.

### Procedure

The examples use 18 → 19; substitute the versions you are upgrading between. Run the
commands on the server as the user that owns the MediPlan quadlets.

If the server is managed by Ansible (homeserver-setup), do steps 1–3 by hand, then use
the playbook for step 4 and continue with step 5. The playbook starts `mediplan-app` as
well as `mediplan-db`, so the app runs its migrations against the new, empty database
before you restore. Step 5 handles that.

1. **Dump from the running old version:**

   ```bash
   podman exec mediplan-db pg_dump -U mediplan -F c mediplan > ~/mediplan/backups/pre-upgrade.dump
   ls -lh ~/mediplan/backups/pre-upgrade.dump   # verify non-empty
   ```

   Keep the dump out of `/tmp`, which may be cleared on reboot. The daily backup timer
   deletes `*.dump` files in `~/mediplan/backups` after 7 days, so copy it elsewhere if you
   want to keep it longer.

2. **Stop services:**

   ```bash
   systemctl --user stop mediplan-app mediplan-db
   ```

3. **Move the old data directory aside** so the new image does not refuse to start. Run this
   with the *old* image (the one still in the quadlet), while `mediplan-db` is stopped:

   ```bash
   podman run --rm -v systemd-mediplan-postgres:/var/lib/postgresql \
     docker.io/postgres:18-alpine \
     mv /var/lib/postgresql/18/docker /var/lib/postgresql/18/docker.pre-19
   ```

   `systemd-mediplan-postgres` is the name Quadlet gives `mediplan-postgres.volume`; check
   with `podman volume ls` if yours differs. Do not remove the volume: the renamed directory
   is the fallback until the upgrade is verified (see step 7).

4. **Update the quadlet image** in `~/.config/containers/systemd/mediplan-db.container`.
   The image is pinned by tag *and* digest, so replace the whole `Image=` line with the one
   from `deploy/quadlets/mediplan-db.container` in the release you are deploying — changing
   only the tag would leave the old digest in place and keep running the old version:

   ```ini
   Image=docker.io/postgres:19-alpine@sha256:<digest from the repo>
   ```

   Verify the volume line reads:

   ```ini
   Volume=mediplan-postgres.volume:/var/lib/postgresql
   ```

   **With homeserver-setup:** instead of editing the file, set `mediplan_postgres_version`
   in `ansible/inventories/homelab/group_vars/mediplan/main.yml` (e.g. `19-alpine`) and run
   `ansible-playbook playbooks/mediplan-setup.yml`. It deploys the quadlet, reloads systemd
   and starts `mediplan-db` *and* `mediplan-app`.

5. **Start the new Postgres and restore:**

   ```bash
   systemctl --user daemon-reload
   systemctl --user start mediplan-db
   systemctl --user stop mediplan-app            # in case it was started (e.g. by the playbook)
   sleep 10
   podman exec mediplan-db postgres --version   # confirm the new major version
   podman exec -i mediplan-db pg_restore -U mediplan -d mediplan -F c \
     --clean --if-exists --exit-on-error < ~/mediplan/backups/pre-upgrade.dump
   ```

   `--clean --if-exists` drops anything already in the new database before restoring. Without
   it, the restore fails with "already exists" errors if the app has already run its
   migrations against the new, empty database. Compare the row counts with the old database,
   e.g. `podman exec mediplan-db psql -U mediplan -d mediplan -c "select count(*) from medications"`.

6. **Start the app:**

   ```bash
   systemctl --user start mediplan-app
   ```

   The `schema_migrations` table is included in the dump, so golang-migrate will not re-run
   migrations. Check in the UI that your data is there.

7. **Remove the old data directory** once you are satisfied with the upgrade:

   ```bash
   podman exec mediplan-db rm -rf /var/lib/postgresql/18
   ```

   To roll back before this step: stop `mediplan-app` and `mediplan-db`, rename
   `18/docker.pre-19` back to `18/docker` (the `podman run … mv` from step 3 with the two
   paths swapped), restore the old `Image=` line, run `systemctl --user daemon-reload`, and
   start `mediplan-db` and `mediplan-app` again. With homeserver-setup, set
   `mediplan_postgres_version` back and re-run the playbook instead of editing `Image=`
   yourself. The old version finds its data and ignores the `19/` directory. Changes made
   after the upgrade are lost.

## Running checks manually

```bash
# Format (auto-fix: gofumpt + goimports)
golangci-lint fmt

# Vet
go vet ./...

# Test (CI adds -race -shuffle=on; -race needs a C compiler)
go test ./...

# Vulnerability check
govulncheck ./...

# Lint (also reports any formatting issues)
golangci-lint run

# Markdown lint
npm run lint:md

# Workflow / Dockerfile security lint
zizmor .github/workflows        # set GH_TOKEN for the online audits
hadolint Dockerfile
trivy config --severity HIGH,CRITICAL .
```
