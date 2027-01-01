# Deployment

MediPlan is two containers: the app and a PostgreSQL database. This folder holds an example
setup as rootless Podman services managed by systemd via
[Quadlets](https://docs.podman.io/en/latest/markdown/podman-systemd.unit.5.html).

## How production runs

Production doesn't use the files in this folder. It runs on a NixOS home server, where both
containers and the backup are part of the system configuration in a private repo.

To deploy a new version, run these in that repo:

```bash
./update-app.sh mediplan X.Y.Z   # a release candidate such as X.Y.Z-rc.N works too
./deploy.sh switch               # or "test" to try it without making it permanent
```

`update-app.sh` first checks where the image came from (see
[Verifying where an image came from](#verifying-where-an-image-came-from)) and stops if the check
fails. It then pins the verified digest in the configuration. The check needs the GitHub CLI
logged in to github.com (`gh auth login`).

## Running it with Quadlets

1. Copy the files from `deploy/quadlets/` to `~/.config/containers/systemd/`. Pin the app image
   to the release you want instead of `:latest`.
2. Create `~/mediplan/env` from [`.env.example`](../.env.example) and make it readable only for
   you (`chmod 600`). In `DATABASE_URL`, the host is `mediplan-db`, the name of the database
   container. Replace the example values, above all `ADMIN_PASS` and `SESSION_SECRET`. To change
   the database password, set it in `DATABASE_URL` and in `mediplan-db.container`.
3. Let the services run without an open session, then start them:

   ```bash
   loginctl enable-linger
   systemctl --user daemon-reload
   systemctl --user start mediplan-db mediplan-app
   ```

The app listens on port 8080 over plain HTTP. For HTTPS, put a reverse proxy in front of it and
set `APP_URL` to the public address. The optional OIDC login uses that address too, see
[OIDC login](../DEVELOPMENT.md#oidc-login-optional).

To update, change the `Image=` line, then run `systemctl --user daemon-reload` and
`systemctl --user restart mediplan-app`. Migrations run when the app starts.

## PostgreSQL Major Version Upgrade

Major PostgreSQL version upgrades (e.g. 18 → 19) require a manual dump/restore cycle — the
on-disk format is incompatible between major versions. See `DEVELOPMENT.md` for the full procedure.

**Volume mount path:** the Quadlet volume must be mounted at `/var/lib/postgresql` (not
`/var/lib/postgresql/data`). PostgreSQL 18+ stores data in a versioned subdirectory
(`/var/lib/postgresql/<major>/docker`) and refuses to start if a volume is mounted at the old `/data` path.

## Database Backups

The timer in `deploy/systemd/` writes a daily `pg_dump` to `~/mediplan/backups/` and deletes dumps
after 7 days. Copy both files to `~/.config/systemd/user/`, then:

```bash
systemctl --user daemon-reload
systemctl --user enable --now mediplan-backup.timer
```

The dumps stay on the same machine, so copy them elsewhere as well, e.g. with restic. Production
has its own backup job, which saves a dump together with the database files.

### Restore

```bash
# Inspect a dump
pg_restore --list ~/mediplan/backups/mediplan-<date>.dump

# Full restore (drops and recreates all objects)
podman cp ~/mediplan/backups/mediplan-<date>.dump mediplan-db:/tmp/
podman exec mediplan-db pg_restore -U mediplan -d mediplan --clean /tmp/mediplan-<date>.dump
```

## Useful Commands

```bash
# Status
systemctl --user status mediplan-app
systemctl --user status mediplan-db

# Logs
journalctl --user -u mediplan-app -f
journalctl --user -u mediplan-db -f

# Stop / start
systemctl --user stop mediplan-app
systemctl --user start mediplan-app

# List running containers
podman ps
```

## Troubleshooting

### Firewall blocks port 8080

Distributions with `firewalld`, such as CentOS Stream, block the port by default:

```bash
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --reload
```

### Quadlet-generated units cannot be `enable`d

Use `start` instead of `enable --now` — Quadlet units are already wired to `default.target`:

```bash
systemctl --user start mediplan-db
systemctl --user start mediplan-app
```

### Trailing whitespace in DATABASE_URL breaks the SSL mode

If `DATABASE_URL` contains a trailing space after `sslmode=disable`, PostgreSQL rejects the connection.
Check `~/mediplan/env` for trailing whitespace.

### Pulling the image

The image on GHCR is public, so pulling it needs no login or token:

```bash
podman pull ghcr.io/draptik/mediplan:<version>
```

A stale or expired entry for `ghcr.io` in `~/.config/containers/auth.json` can still make a
pull fail with an authentication error. Remove it with `podman logout ghcr.io`.

### Verifying where an image came from

Every image `publish.yml` pushes carries signed SLSA build provenance, stored on GitHub.
Production's `update-app.sh` checks it for every new version: the image must have been built by
`publish.yml` in this repo from the tag `v<version>`, or the script stops.

That script hard-codes the workflow file name `publish.yml` and the tag formats `vX.Y.Z` and
`vX.Y.Z-rc.N`. Renaming the workflow or changing the tag format breaks deploys until the script
is updated to match.

To run the same check by hand, with the GitHub CLI logged in to github.com:

```bash
gh attestation verify oci://ghcr.io/draptik/mediplan:X.Y.Z \
  --repo draptik/MediPlan \
  --signer-workflow draptik/MediPlan/.github/workflows/publish.yml \
  --source-ref refs/tags/vX.Y.Z
```

It prints the source commit and workflow run, and exits non-zero if no matching
attestation exists. Images published before provenance was added (up to and including
the one pinned at `sha256:4ddda96…`) have none and fail with `HTTP 404`.
