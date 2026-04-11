# MediPlan

![Coverage](https://img.shields.io/badge/Coverage-26.0%25-red)

Personal medication reorder reminder app. Tracks remaining supply and sends a daily email when it's time to reorder.

## How it works

- Enter each medication with daily dose and reorder threshold
- App calculates projected days remaining based on supply and time elapsed
- Daily email at 08:00 when any medication is at or below threshold
- Click "I've ordered" to snooze for 7 days, or update supply to reset

## Stack

Go · Chi · HTMX · PostgreSQL · sqlc · golang-migrate · robfig/cron · Gmail SMTP

## Docs

- [Product specification](SPEC.md)
- [Development setup](DEVELOPMENT.md)
- [Deployment (Podman Quadlets)](deploy/README.md)
