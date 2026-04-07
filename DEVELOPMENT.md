# Development Setup

## Prerequisites

### Go

Install Go 1.26 or later. On Arch Linux:

```bash
sudo pacman -S go
```

Or download from <https://go.dev/dl/>

Verify:

```bash
go version
```

### Go tools

Install lefthook (git hook manager), golangci-lint (linter), govulncheck (vulnerability scanner), golang-migrate (database migrations), and sqlc (SQL code generation):

```bash
go install github.com/evilmartians/lefthook@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install golang.org/x/vuln/cmd/govulncheck@latest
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
golangci-lint version
govulncheck -version
migrate --version
sqlc version
```

### markdownlint-cli2

Install via your system package manager or npm:

```bash
# Arch Linux
sudo pacman -S markdownlint-cli2

# Or via npm
npm install -g markdownlint-cli2
```

Verify:

```bash
markdownlint-cli2 --version
```

## Git hooks

After cloning the repo, install the git hooks:

```bash
lefthook install
```

This sets up a pre-commit hook that runs on every commit:

- `gofmt` — checks formatting
- `go vet` — static analysis
- `golangci-lint` — comprehensive linting (see `.golangci-lint.yml`)
- `markdownlint-cli2` — markdown linting (see `.markdownlint-cli2.yaml`)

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

## Running locally

### Option 1 — Docker Compose (full stack)

The intended way to run the app in production (Proxmox VM):

```bash
cp .env.example .env
docker compose up --build
```

### Option 2 — Local Go server + Docker database (development)

On some systems (e.g. kernels where `veth` is not a loadable module),
`docker compose` networking fails. Use host networking for the database instead:

```bash
# Start PostgreSQL with host networking
docker run -d --name mediplan-db --network=host \
  -e POSTGRES_USER=mediplan \
  -e POSTGRES_PASSWORD=mediplan \
  -e POSTGRES_DB=mediplan \
  postgres:17-alpine

# Copy and adjust .env (use localhost instead of db)
cp .env.example .env
sed -i 's|@db:5432|@localhost:5432|' .env

# Run the server (migrations run automatically)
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

## CI

The same checks run automatically on GitHub Actions for every push and pull request targeting `main`. See `.github/workflows/ci.yml`.

## Running checks manually

```bash
# Format
gofmt -w ./...

# Vet
go vet ./...

# Test
go test ./...

# Vulnerability check
govulncheck ./...

# Lint
golangci-lint run

# Markdown lint
markdownlint-cli2 "**/*.md"
```
