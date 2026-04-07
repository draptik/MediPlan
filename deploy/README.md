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
