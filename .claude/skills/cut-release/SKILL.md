---
name: cut-release
description: Cut a MediPlan release end-to-end — preflight checks, semver version choice (including release candidates), git-cliff changelog preview, tagging, and verifying the publish pipeline. Use when the user asks to "cut a release", "release a new version", "make an rc", "tag a release candidate", or similar.
---

Walk through the full MediPlan release cycle. MediPlan has no release-automation CLI — a release is a (lightweight) git tag pushed to GitHub, which triggers `.github/workflows/publish.yml` to build the image, push it to GHCR, and create the GitHub release with git-cliff-generated notes. This skill is the checklist for doing that correctly.

Treat pushing a tag as a risky, hard-to-reverse action (it fires a real CI/CD publish to GHCR and creates a public GitHub release). Always confirm the exact tag with the user before pushing it — never push a release tag on your own initiative.

## 0. Orient

- Confirm the working tree is clean (`git status`) and the current branch is `main`, up to date with `origin/main` (`git fetch && git log HEAD..origin/main`). A release is always cut from `main` at a commit that has already merged via PR — never from a feature branch, and never with uncommitted changes.
- List the most recent tags for context: `git tag --sort=-creatordate | head -10`.
- Diff since the last stable tag to see what's actually shipping: `git log <last-tag>..HEAD --oneline`.

## 1. Preflight checks

Reproduce what CI (`.github/workflows/ci.yml`) checks, locally, before tagging anything. Don't rely on a green CI run alone if commits have landed since — re-run:

```bash
go vet ./...
go test ./...
govulncheck ./...
golangci-lint run
npm ci && node_modules/.bin/eslint .
npx playwright install chromium --with-deps && npx playwright test
npm run lint:md
zizmor .github/workflows        # GH_TOKEN=$(gh auth token) for the online audits
hadolint Dockerfile
trivy config --exit-code 1 --severity HIGH,CRITICAL .
```

`npm run lint:md` runs the markdownlint-cli2 version pinned in `package.json`, the same
one CI uses; `.markdownlint-cli2.yaml` excludes `node_modules/**`.

If any of these fail, stop and fix (or ask the user how to proceed) before continuing — do not tag on a red preflight.

Also sanity-check the version wiring: `internal/version/version.go` is overridden at build time via `-ldflags -X`, so nothing in-repo needs a manual version bump. The tag itself is the single source of truth for the version.

## 2. Choose the version (semver)

MediPlan uses `MAJOR.MINOR.PATCH`, tagged as `vX.Y.Z`. Bump guide:

| Change | Bump |
|---|---|
| Breaking change (schema migration requiring manual steps, changed env vars) | MAJOR |
| New feature, backwards-compatible | MINOR |
| Bug fix, style change, config tweak | PATCH |

Look at the actual commits since the last tag (gitmoji prefixes map directly: `✨` feat → likely MINOR, `🐛`/`🔧`/`📝`/`♻️`/`⚡️`/`✅`/`💄`/`👷` → usually PATCH, anything with a manual migration/env-var note → MAJOR) and propose a version to the user. Ask if it's ambiguous — don't silently guess on a MAJOR bump.

### Release candidates

For a risky or large change, cut one or more release candidates first: `vX.Y.Z-rc.N` (e.g. `v1.6.0-rc.1`, `v1.6.0-rc.2`). RC tags:

- Match `publish.yml`'s trigger (`v[0-9]+.[0-9]+.[0-9]+-rc.[0-9]+`) and `cliff.toml`'s `tag_pattern`, so they run the exact same build/publish/release pipeline as a real release.
- Produce a GHCR image tagged only with the full RC string (e.g. `ghcr.io/draptik/mediplan:1.6.0-rc.1`) — `docker/metadata-action`'s semver type does **not** extend `{{major}}` / `{{major}}.{{minor}}` or move `latest` for a prerelease, so RC images can never accidentally become the tag someone pulls by default.
- Create a GitHub release marked **prerelease** (handled automatically by the `Detect prerelease` step in `publish.yml`, which passes `--prerelease` to `gh release create` when the tag contains `-rc.`).

Iterate `rc.1`, `rc.2`, ... as needed. Once an RC has been validated (see Step 5 for how to pull and smoke-test the image), cut the final `vX.Y.Z` tag at the same or a later commit — RCs are disposable pre-flight artifacts, not something that needs cleanup.

## 3. Preview the changelog

Before tagging, show the user what git-cliff will actually generate, so surprises (miscategorized or missing commits) surface before they're baked into a public release:

```bash
# Final release (vX.Y.Z): ignore RC tags, matching publish.yml
GITHUB_TOKEN=$(gh auth token) git-cliff --unreleased --tag vX.Y.Z --strip header \
  --tag-pattern '^v[0-9]+\.[0-9]+\.[0-9]+$'

# Release candidate (vX.Y.Z-rc.N)
GITHUB_TOKEN=$(gh auth token) git-cliff --unreleased --tag vX.Y.Z-rc.N --strip header
```

Use the version chosen in step 2 for `vX.Y.Z`. For a final release, `publish.yml` passes the same `--tag-pattern`, so its notes cover everything since the previous *final* release and not just the commits since the last RC. `--unreleased` renders the commits since the last tag under that heading; `--latest` would instead re-render the *previous* release. `cliff.toml` fetches PR metadata from the GitHub API; the repo is public, so the token isn't strictly needed, but it avoids the 60-requests-per-hour limit for unauthenticated calls. If a commit doesn't show up under the group you expect, check it matches one of the gitmoji patterns in `cliff.toml`'s `commit_parsers` (`✨ 🐛 🔒 ♻️ ⚡️ ✅ 📝 💄 🔧 👷`) — anything else is silently dropped (`filter_commits = true`).

## 4. Tag and push

Confirm the exact tag string with the user, then:

```bash
git tag vX.Y.Z
git push origin vX.Y.Z
```

(Use `git push --tags` only if you intend to push *all* local tags — prefer pushing the single new tag explicitly to avoid pushing something unintended.)

This fires `publish.yml`, which:

1. Builds and pushes the Docker image to `ghcr.io/draptik/mediplan` (tagged with the exact version, and — for non-RC tags — also `{{major}}.{{minor}}`, `{{major}}`, and `latest`).
2. Bakes the version into the binary via `-ldflags -X ...internal/version.Version=vX.Y.Z` (shown in the page footer).
3. Attests signed SLSA build provenance for the pushed image digest (`actions/attest`; the attestation is stored on GitHub, not in GHCR).
4. Generates release notes with git-cliff and creates the GitHub release (`--prerelease` for RC tags).

## 5. Verify

- Watch the run: `gh run list --workflow=publish.yml --limit 1` then `gh run watch <id>`.
- Confirm the GHCR tags landed: `gh api /orgs/draptik/packages/container/mediplan/versions 2>/dev/null || echo "check https://github.com/draptik/MediPlan/pkgs/container/mediplan manually"`.
- Confirm the GitHub release exists and reads correctly: `gh release view vX.Y.Z`.
- Confirm the build provenance verifies (proves the image was built by `publish.yml` in this repo):

  ```bash
  gh attestation verify oci://ghcr.io/draptik/mediplan:X.Y.Z \
    --repo draptik/MediPlan \
    --signer-workflow draptik/MediPlan/.github/workflows/publish.yml
  ```

- Optionally pull and smoke-test the image locally, especially for an RC:

  ```bash
  docker pull ghcr.io/draptik/mediplan:X.Y.Z
  docker run --rm -p 8080:8080 ghcr.io/draptik/mediplan:X.Y.Z
  ```

## If the tag push doesn't trigger a run

See `DEVELOPMENT.md`'s "When no workflows run at all" and "If a tag push didn't publish" sections — check GitHub status first, then either re-run via `workflow_dispatch` (only works if the tagged commit already contains the dispatch trigger) or delete and re-push the tag at a fresh commit. Never force-push over an existing *published* release tag — treat published tags as immutable; if a tag was cut against the wrong commit, cut a new patch/rc tag instead of moving it, unless the user explicitly confirms otherwise.
