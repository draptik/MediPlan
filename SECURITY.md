# Security Policy

## Supported versions

Only the latest release gets security fixes. Fixes ship as a new patch release, published
to `ghcr.io/draptik/mediplan` with the usual version tags.

## Reporting a vulnerability

Please **do not** open a public issue for a security problem. Report it privately via
[GitHub's private vulnerability reporting](https://github.com/draptik/MediPlan/security/advisories/new)
instead.

Helpful details:

- the affected version (shown in the page footer, or `GET /healthz`)
- steps to reproduce, or a proof of concept
- what an attacker could do with it

MediPlan is a personal project maintained in spare time, so responses are best effort and
may take a while. Once a fix is released, the advisory will be published and you'll be
credited, unless you'd rather not be.

## Scope

MediPlan is a self-hosted, single-user app. These are in scope:

- the application code in this repository
- the container image published from it
- the CI/CD workflows in `.github/workflows/`

These are the operator's responsibility and out of scope:

- network exposure: the app is meant to run on an internal network, not on the open internet
- TLS termination
- strength of the configured credentials and `SESSION_SECRET`
- backups and host hardening
