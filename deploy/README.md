# Deployment — Rootless Podman Quadlets

MediPlan runs as a rootless Podman service managed by systemd via [Quadlets](https://docs.podman.io/en/latest/markdown/podman-systemd.unit.5.html).

Deployment is managed by Ansible from the [homeserver-setup](https://github.com/draptik/homeserver-setup) repo.

## Deploying / Updating

To deploy a new version, bump `mediplan_version` in `ansible/inventories/homelab/group_vars/mediplan/main.yml`
in the homeserver-setup repo and run:

```bash
ansible-playbook playbooks/mediplan-setup.yml
```

The playbook first checks where the image came from (see
[Verifying where an image came from](#verifying-where-an-image-came-from)) and stops if the check
fails. It then pins the verified digest in the Quadlet (`Image=ghcr.io/draptik/mediplan@sha256:…`),
pulls the image by that digest (public on GHCR, no login needed), and restarts the app.

The check runs on the Ansible control node, so the GitHub CLI there must be logged in to
github.com (`gh auth login`).

The Quadlet files in `deploy/quadlets/` are a reference copy. Ansible deploys its own templates, so
the `:latest` tag in `mediplan-app.container` never reaches production.

## PostgreSQL Major Version Upgrade

Major PostgreSQL version upgrades (e.g. 18 → 19) require a manual dump/restore cycle — the
on-disk format is incompatible between major versions. See `DEVELOPMENT.md` for the full procedure.

**Volume mount path:** the Quadlet volume must be mounted at `/var/lib/postgresql` (not
`/var/lib/postgresql/data`). PostgreSQL 18+ stores data in a versioned subdirectory
(`/var/lib/postgresql/<major>/docker`) and refuses to start if a volume is mounted at the old `/data` path.

## Database Backups

Daily `pg_dump` backups are written to `~/mediplan/backups/` by a systemd timer (also deployed by Ansible).
Dumps are rotated after 7 days. A restic job ships them off-VM to the NAS.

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

CentOS Stream 10 runs `firewalld` with a restrictive default policy:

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
The deploy playbook checks it automatically on every run: the image must have been built
by `publish.yml` in this repo from the tag `v<mediplan_version>`, or the play stops.
It needs the GitHub CLI logged in to github.com on the control node, but no
`podman login ghcr.io`: `gh` looks up the image digest anonymously, so the shared
`auth.json` is left alone.

The deploy role (`roles/mediplan/tasks/main.yml` in homeserver-setup) hard-codes the
workflow file name `publish.yml` and the `v<version>` tag format. Renaming the workflow or
changing the tag format breaks deploys until the role is updated to match.

To run the same check by hand:

```bash
gh attestation verify oci://ghcr.io/draptik/mediplan:X.Y.Z \
  --repo draptik/MediPlan \
  --signer-workflow draptik/MediPlan/.github/workflows/publish.yml \
  --source-ref refs/tags/vX.Y.Z
```

It prints the source commit and workflow run, and exits non-zero if no matching
attestation exists. Images published before provenance was added (up to and including
the one pinned at `sha256:4ddda96…`) have none and fail with `HTTP 404`.
