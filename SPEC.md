# MediPlan — Product Specification

## Problem

The user takes medication regularly. MediPlan reminds the user to reorder medication early enough so they never run out.

## Core Logic

- User enters current supply and daily dose per medication
- App calculates projected days remaining: `current_supply - (days_since_last_updated × daily_dose)`
- When days remaining ≤ reorder threshold, daily reminders are sent via email
- Reminders repeat daily until the user confirms they've ordered or updates their supply

## Data Model

Each medication record contains:

| Field | Type | Notes |
|---|---|---|
| `name` | string | e.g. "Metformin 500mg" |
| `current_supply` | int | units (pills, patches, etc.) |
| `daily_dose` | int | units per day |
| `reorder_threshold_days` | int | remind when X days remain |
| `package_size` | int | units per package, used for refill |
| `notes` | string (optional) | free text, e.g. pharmacy info |
| `last_updated` | timestamp | when supply was last set by user |
| `ordered_at` | timestamp (nullable) | set when user clicks "I've ordered"; also editable on the Edit form |

## Reminder Logic

- Daily cron job runs at the time configured by `NOTIFY_TIME` (default **08:00**), interpreted in the `TIMEZONE` timezone
- Sends one email listing **all** medications at or below their threshold
- Repeats daily until resolved
- If projected supply ≤ 0: reminder continues with urgent subject line
- "I've ordered" snooze: suppresses reminders until the supply is refilled (no fixed duration)
- Snooze clears when user updates supply

## User Interface

1. **Login** — username/password form, plus a link to the OIDC login when that is configured
2. **Dashboard** — all medications listed, color-coded (green/yellow/red by days remaining)
3. **Add medication** — form: name, package size, daily dose, threshold, notes (supply initialised to package size)
4. **Edit medication** — same form pre-filled, plus current supply and ordered date fields (ordered date: blank clears the snooze, future dates rejected)
5. **Update supply** — enter new pill count after refill, resets countdown
6. **"I've ordered"** — per-medication button, snoozes reminders until supply is refilled
7. **Delete medication**

## Tech Stack

| Layer | Choice |
|---|---|
| Language | Go |
| HTTP router | Chi |
| Templating | html/template + HTMX |
| Database | PostgreSQL |
| SQL layer | sqlc (type-safe generated code from raw SQL) |
| Migrations | golang-migrate |
| Auth | Single user — username + password via env vars, session cookie (24h, or 30 days with "remember me"); optional OIDC login |
| Email | Gmail SMTP with App Password |
| Cron | robfig/cron (in-process scheduler) |
| Config | .env + godotenv |

## Deployment

- Two Podman containers (app + PostgreSQL) managed by systemd
- Hosted on a NixOS home server, configured in a private repo; `deploy/` holds an example setup with rootless Podman Quadlets
- Internal network only, behind a reverse proxy with HTTPS; external access via VPN
- Container image published to GHCR on semver tag push (see `DEVELOPMENT.md` for the release process)
- Daily backup with `pg_dump` and restic to another machine, set up outside this project
- Timezone: `Europe/Berlin`

## Auth

Single-user application. Credentials (username + password) configured via environment variables. No user registration or password reset flow needed.

The session cookie is valid for 24 hours by default. A "Remember me" checkbox on the login form extends this to `REMEMBER_ME_DAYS` (default 30) and persists the cookie across browser restarts.

### Optional OIDC login

Besides the password, the user can log in through an OpenID Connect provider such as Authelia (authorization code flow with PKCE). It is off unless the `OIDC_*` variables are set.

- **One allowed account:** only the provider account named in `OIDC_USERNAME` gets in, compared with the `preferred_username` claim, ignoring case. Use only a provider where users can't change their own username.
- **Independent of the provider:** MediPlan contacts it only when someone uses the login. Startup, reminders and the password login work while it is down.
- **Session:** the same cookie as for the password login, always valid for `REMEMBER_ME_DAYS`. Blocking the account at the provider doesn't end a running session; changing `SESSION_SECRET` ends all of them.
- **Logout is local:** it ends the MediPlan session, not the one at the provider.
- **Address:** the login always runs on `APP_URL`, because the provider redirects back there.

## Out of Scope (v1)

- Drug database lookup (medication names entered manually)
- Multi-user / family accounts
- Mobile app (web-only for now)
- Push notifications (email only)
- Dose logging / adherence tracking
- Offsite backup / encrypted archiving (restic or similar — operator responsibility, not part of this project)
