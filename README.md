# MediPlan

![CI](https://github.com/draptik/MediPlan/actions/workflows/ci.yml/badge.svg)
![Coverage](https://img.shields.io/badge/Coverage-64.5%25-yellow)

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
