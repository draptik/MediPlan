# Deployment — Rootless Podman Quadlets

MediPlan runs as a rootless Podman service managed by systemd via [Quadlets](https://docs.podman.io/en/latest/markdown/podman-systemd.unit.5.html).

Deployment is managed by Ansible from the [homeserver-setup](https://github.com/draptik/homeserver-setup) repo.

## Deploying / Updating

To deploy a new version, bump `mediplan_version` in `ansible/inventories/homelab/group_vars/mediplan/main.yml`
in the homeserver-setup repo and run:

```bash
ansible-playbook playbooks/mediplan-setup.yml
```

The playbook handles GHCR authentication, pulls the new image, updates the Quadlet files, and restarts the app.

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

### GHCR requires a classic PAT

Pulling from GHCR requires a GitHub **classic** Personal Access Token with `read:packages` + `repo` scope.
Fine-grained tokens do not support GHCR. Always use `--authfile`:

```bash
podman login --authfile ~/.config/containers/auth.json ghcr.io
podman pull --authfile ~/.config/containers/auth.json ghcr.io/draptik/mediplan:<version>
```
