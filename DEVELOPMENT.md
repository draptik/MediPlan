# Development Setup

## Prerequisites

### Go

Install Go 1.21 or later. On Arch Linux:

```bash
sudo pacman -S go
```

Or download from <https://go.dev/dl/>

Verify:

```bash
go version
```

### Go tools

Install lefthook (git hook manager), golangci-lint (linter), golang-migrate (database migrations), and sqlc (SQL code generation):

```bash
go install github.com/evilmartians/lefthook@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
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

## Database

Migrations run automatically on server startup. To run them manually:

```bash
migrate -path migrations -database "$DATABASE_URL" up
```

To regenerate sqlc code after modifying queries in `db/queries/`:

```bash
sqlc generate
```

## CI

The same checks run automatically on GitHub Actions for every push and pull request targeting `main`. See `.github/workflows/ci.yml`.

## Running checks manually

```bash
# Format
gofmt -w ./...

# Vet
go vet ./...

# Lint
golangci-lint run

# Markdown lint
markdownlint-cli2 "**/*.md"
```
