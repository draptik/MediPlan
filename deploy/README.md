# Deployment — Rootless Podman Quadlets

MediPlan runs as a rootless Podman service managed by systemd via [Quadlets](https://docs.podman.io/en/latest/markdown/podman-systemd.unit.5.html).

## Prerequisites

On the Proxmox VM:

- Podman ≥ 4.4 (Quadlet support was added in 4.4)
- systemd user session enabled for your user (`loginctl enable-linger <user>`)

```bash
# Verify Podman version
podman --version

# Enable linger so services start without an active login session
loginctl enable-linger $(whoami)
```

## First-time Setup

### 1. Copy Quadlet files

```bash
mkdir -p ~/.config/containers/systemd
cp deploy/quadlets/* ~/.config/containers/systemd/
```

### 2. Create the env file

Create `~/mediplan/env` on the VM — **never commit this file**.

```bash
mkdir -p ~/mediplan
cp .env.example ~/mediplan/env
$EDITOR ~/mediplan/env   # fill in real values
```

Required variables (see `.env.example` for the full list):

```text
DATABASE_URL=postgres://mediplan:mediplan@mediplan-db:5432/mediplan?sslmode=disable
ADMIN_USER=...
ADMIN_PASS=...
SESSION_SECRET=...
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=...
SMTP_PASS=...
NOTIFY_EMAIL=...
APP_URL=...
TIMEZONE=Europe/Berlin
```

### 3. Authenticate with GHCR

The app image is hosted on GitHub Container Registry (private). Log in once:

```bash
podman login ghcr.io
# username: your GitHub username
# password: a GitHub personal access token with read:packages scope
```

### 4. Start services

```bash
systemctl --user daemon-reload
systemctl --user enable --now mediplan-db
systemctl --user enable --now mediplan-app
```

## Updating

After a new image is published to GHCR (happens automatically on merge to `main`):

```bash
podman pull ghcr.io/draptik/mediplan:latest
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

`podman pull ghcr.io/draptik/mediplan:latest` requires a GitHub Personal Access Token (classic) with `read:packages` scope. Fine-grained tokens do not support GHCR. Log in once per session:

```bash
podman login ghcr.io
```

Note: credentials may not persist across reboots. Consider making the GHCR package public (the source repo can remain private) to avoid needing authentication for pulls.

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
