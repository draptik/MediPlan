# Deployment — Rootless Podman Quadlets

MediPlan runs as a rootless Podman service managed by systemd via [Quadlets](https://docs.podman.io/en/latest/markdown/podman-systemd.unit.5.html).

## Fresh VM Setup (step-by-step)

Tested on CentOS Stream 10 with Podman 5.x.

### 1. System updates and prerequisites

```bash
sudo dnf update -y
sudo reboot
```

After reboot:

```bash
# Verify Podman version (need ≥ 4.4)
podman --version

# Install QEMU guest agent (enables clean shutdown/snapshot from Proxmox)
sudo dnf install -y qemu-guest-agent
sudo systemctl enable --now qemu-guest-agent

# Set timezone
sudo timedatectl set-timezone Europe/Berlin
```

### 2. Enable linger

Required so systemd user services start on boot without an active login session:

```bash
loginctl enable-linger $(whoami)

# Verify
loginctl show-user $(whoami) | grep Linger
# Linger=yes
```

### 3. Open firewall port

CentOS Stream 10 blocks all ports by default:

```bash
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --reload
```

### 4. Copy Quadlet files

From your local machine:

```bash
scp deploy/quadlets/* <user>@<vm-ip>:~/.config/containers/systemd/
```

Or on the VM directly after cloning the repo:

```bash
mkdir -p ~/.config/containers/systemd
cp deploy/quadlets/* ~/.config/containers/systemd/
```

### 5. Verify Quadlet generator output

Before starting anything, confirm all four units generate cleanly:

```bash
mkdir -p /tmp/quadlet-test
/usr/lib/systemd/user-generators/podman-user-generator /tmp/quadlet-test /tmp/quadlet-test /tmp/quadlet-test
ls /tmp/quadlet-test/
```

Expected output (no errors, four units):

```text
default.target.wants  mediplan-app.service  mediplan-db.service
mediplan-network.service  mediplan-postgres-volume.service
```

If you see "requested Quadlet unit not found" errors, check the Troubleshooting section below.

### 6. Create the env file

**On the VM** — never commit this file:

```bash
mkdir -p ~/mediplan
```

Copy `.env.example` from the repo to the VM (e.g. via `scp`), then edit it:

```bash
scp .env.example <user>@<vm-ip>:~/mediplan/env
```

On the VM:

```bash
nano ~/mediplan/env
```

Key values to set correctly:

```text
DATABASE_URL=postgres://mediplan:mediplan@mediplan-db:5432/mediplan?sslmode=disable
SESSION_SECRET=<output of: openssl rand -base64 32>
```

Watch out for trailing whitespace — especially after `sslmode=disable`. See Troubleshooting below.

### 7. Authenticate with GHCR

Use a GitHub **classic** Personal Access Token with `read:packages` scope (fine-grained tokens do not support GHCR):

```bash
podman login ghcr.io
# username: draptik
# password: <classic PAT with read:packages>
```

### 8. Start services

```bash
systemctl --user daemon-reload
systemctl --user start mediplan-db
systemctl --user start mediplan-app
```

Note: use `start`, not `enable --now` — generated Quadlet units cannot be enabled directly.

### 9. Verify

```bash
systemctl --user status mediplan-app
```

Then open `http://<vm-hostname>:8080` in a browser.

### 10. Test auto-start after reboot

```bash
sudo reboot
```

After the VM comes back:

```bash
systemctl --user status mediplan-app
systemctl --user status mediplan-db
```

Both should show `active (running)` without any manual intervention.

## Database Backups

Daily `pg_dump` backups are managed by a systemd timer. Dumps are written to `~/mediplan/backups/` and rotated after 7 days. From there, use restic (or your preferred tool) to ship them off-VM.

### Install

```bash
cp deploy/systemd/mediplan-backup.timer ~/.config/systemd/user/
cp deploy/systemd/mediplan-backup.service ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now mediplan-backup.timer
```

### Verify

```bash
# Check the timer is scheduled
systemctl --user list-timers mediplan-backup.timer

# Run a backup immediately (without waiting for midnight)
systemctl --user start mediplan-backup.service

# Check the result
ls ~/mediplan/backups/
```

### Restore

```bash
# List tables / inspect dump
pg_restore --list ~/mediplan/backups/mediplan-<date>.dump

# Full restore (drops and recreates all objects)
# pg_restore's custom format requires random access — copy the file into the container first
podman cp ~/mediplan/backups/mediplan-<date>.dump mediplan-db:/tmp/
podman exec mediplan-db pg_restore -U mediplan -d mediplan --clean /tmp/mediplan-<date>.dump
```

## Updating

After a new image is published to GHCR (triggered by a semver tag push — see `DEVELOPMENT.md` for the release process):

```bash
podman pull --authfile ~/.config/containers/auth.json ghcr.io/draptik/mediplan:latest
systemctl --user restart mediplan-app
```

## Troubleshooting / Known Gotchas

Issues encountered during the first VM setup, documented to save time on future deployments.

### Firewall blocks port 8080

CentOS Stream 10 runs `firewalld` with a restrictive default policy. The app starts and appears healthy but is unreachable in the browser until you open the port:

```bash
sudo firewall-cmd --permanent --add-port=8080/tcp
sudo firewall-cmd --reload
```

### Generated Quadlet units cannot be `enable`d

`systemctl --user enable --now mediplan-db` fails with:

```text
Failed to enable unit: Unit ... is transient or generated
```

Quadlet-generated units are already wired to `default.target` via `WantedBy=default.target` in the `[Install]` section. Use `start` instead:

```bash
systemctl --user start mediplan-db
systemctl --user start mediplan-app
```

They will auto-start on boot without needing to be explicitly enabled.

### Quadlet network file name must match the Network= reference

The `.container` files reference `Network=mediplan.network`. The network Quadlet file must be named exactly `mediplan.network` — not `mediplan-network.network`. A mismatch causes the generator to fail silently with "requested Quadlet unit not found".

Verify the generator output before starting services:

```bash
mkdir -p /tmp/quadlet-test
/usr/lib/systemd/user-generators/podman-user-generator /tmp/quadlet-test /tmp/quadlet-test /tmp/quadlet-test
ls /tmp/quadlet-test/
```

All four units (`mediplan-app.service`, `mediplan-db.service`, `mediplan-network.service`, `mediplan-postgres-volume.service`) should appear with no error output.

### `systemctl --user enable --now` requires an active user session at boot

Without `loginctl enable-linger`, systemd user services only run while a user is logged in. Enable linger once:

```bash
loginctl enable-linger $(whoami)
```

Verify:

```bash
loginctl show-user $(whoami) | grep Linger
# Linger=yes
```

### Env file path is exact — typos will silently break things

The Quadlet `EnvironmentFile=%h/mediplan/env` expands to `~/mediplan/env`. If the directory is named differently (e.g. `~/mediaplan/`), the container will fail to start. Double-check:

```bash
ls ~/mediplan/env
```

### Trailing whitespace in DATABASE_URL breaks the SSL mode

If `DATABASE_URL` contains a trailing space after `disable` (e.g. `sslmode=disable` followed by a space), PostgreSQL rejects the connection with:

```text
unsupported sslmode "disable "; only "require" (default), "verify-full", "verify-ca", and "disable" supported
```

Open `~/mediplan/env` and ensure `sslmode=disable` has no trailing space.

### GHCR requires authentication for private images

Pulling a private GHCR image requires a GitHub **classic** Personal Access Token with both `read:packages` **and** `repo` scope. Fine-grained tokens do not support GHCR. The `repo` scope is required because the package is linked to a private repository.

Always use `--authfile` for both login and pull — without it, credentials are stored in the system keyring which is not accessible on a headless VM:

```bash
podman login --authfile ~/.config/containers/auth.json ghcr.io
podman pull --authfile ~/.config/containers/auth.json ghcr.io/draptik/mediplan:latest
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
