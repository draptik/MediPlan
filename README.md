# MediPlan

[![CI](https://github.com/draptik/MediPlan/actions/workflows/ci.yml/badge.svg)](https://github.com/draptik/MediPlan/actions/workflows/ci.yml)
![Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fdraptik%2FMediPlan%2Fbadges%2Fcoverage.json)
[![Release](https://img.shields.io/github/v/release/draptik/MediPlan?sort=semver)](https://github.com/draptik/MediPlan/releases/latest)
[![Go version](https://img.shields.io/github/go-mod/go-version/draptik/MediPlan)](https://github.com/draptik/MediPlan/blob/main/go.mod)
![Top language](https://img.shields.io/github/languages/top/draptik/MediPlan)
![Languages](https://img.shields.io/github/languages/count/draptik/MediPlan)
[![Last commit](https://img.shields.io/github/last-commit/draptik/MediPlan)](https://github.com/draptik/MediPlan/commits/main)
[![Renovate](https://img.shields.io/badge/renovate-enabled-brightgreen?logo=renovatebot)](https://github.com/draptik/MediPlan/blob/main/renovate.json)
[![License: MIT](https://img.shields.io/github/license/draptik/MediPlan)](LICENSE)

Personal medication reorder reminder app. Tracks remaining supply and sends a daily email when it's time to reorder.

## How it works

- Enter each medication with daily dose and reorder threshold
- App calculates projected days remaining based on supply and time elapsed
- Daily email at 08:00 when any medication is at or below threshold
- Click "I've ordered" to snooze for 7 days, or update supply to reset

## Stack

Go · Chi · HTMX · PostgreSQL · sqlc · golang-migrate · robfig/cron · Gmail SMTP

## AI usage

This project is developed with the help of [Claude Code](https://claude.com/claude-code).
Its project instructions live in `CLAUDE.md` and `.claude/`. Changes still go through
the same pull requests, CI checks and review as any other change.

## Docs

- [Product specification](SPEC.md)
- [Development setup](DEVELOPMENT.md)
- [Deployment](deploy/README.md)
