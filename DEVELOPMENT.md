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

Install lefthook (git hook manager) and golangci-lint (linter):

```bash
go install github.com/evilmartians/lefthook@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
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
