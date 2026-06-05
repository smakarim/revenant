# Revenant — Deleted-Commit Secret Miner

**Status:** Design approved (pending written-spec review)
**Date:** 2026-06-05
**Working name:** Revenant — "the secrets that came back from the dead"

## Problem

Bug-bounty hunters and defenders both miss a large, proven attack surface: secrets in
**deleted, force-pushed, and dangling commits**. GitHub retains these commit objects
seemingly forever, and they remain retrievable even after a developer "removes" them by
force-pushing over them, deleting a fork, or making a repo private. Revoking-and-deleting is
*not* remediation — the credential stays reachable until it is actually rotated. This surface
has produced real, high-value findings (Sharon Brizinov / Truffle Security mined ~$25K in
bounties this way, including a GitHub PAT with admin over all Istio repos).

Existing capability is fragmented and hard to use:
- `trufflehog github-experimental --object-discovery` exists but is slow and fiddly.
- `force-push-scanner` exists but requires BigQuery plumbing.
- Neither is keyless, integrated, deduplicated, or correlated back to the leaking developer.

**The gap is usability + integration, not raw capability.** Revenant closes it.

## Goals

- **Zero-config, keyless by default.** `revenant --org acme` runs with no signup, no API
  keys, no subscription — waybackurls/gau ergonomics.
- **Targeted.** The user points it at an org, user, or repo list. Not internet-wide scanning.
- **Find what others miss.** Recover deleted / force-pushed / dangling commits, scan them for
  secrets, and confirm which secrets are **still live**.
- **Actionable output.** Dedup identical secrets, correlate each back to org → repo → commit →
  author, and rank by transparent blast-radius score.
- **Adoptable.** Single static Go binary; thin dependencies; community-tunable config.

## Non-Goals

- Internet-wide / "scan all of GitHub" research mode (possible future mode; not now).
- Reinventing secret detection or validation — we wrap TruffleHog.
- Non-GitHub hosts (GitLab/Gitea/Bitbucket) — out of scope for v1.
- A hosted service, web UI, or database. CLI + files only.

## Targeting Model

User supplies one of:
- `--org <name>` — all repos under an organization
- `--user <name>` — all repos under a user
- `--repos a/b,a/c` — explicit repo list
- `--repos-file <path>` — newline-delimited repo list

`target` resolves any of these into a concrete repo list (keyless via web/listing endpoints;
faster with an optional PAT).

## Credentials Philosophy

- **Keyless by default.** Discovery uses free public datasets; commit fetching uses GitHub's
  **web** endpoints (`.patch`/`.diff`), which resolve dangling commits and need no auth.
- **GitHub PAT optional, for speed.** `--tokens <file|csv>` supplies one or more PATs. The
  scheduler parallelizes across them and uses the higher authenticated rate limits. Omitting
  them falls back to IP-rate-limited keyless operation — slower, but it runs.
- **No GCP / BigQuery / paid services, ever.**
- TruffleHog *validation* calls third-party services (AWS, Stripe, …) to check liveness —
  inherent to "is it live," needs no GitHub auth and no user subscription.

## Architecture

A Go CLI running a staged pipeline. Each stage is a small `internal/` package behind a clean
interface, independently testable.

```
target → [Discover] → hidden commit SHAs → [Fetch] → commit patches
       → [Detect] → candidate secrets → [Validate] → live secrets
       → [Correlate+Dedup] → [Report]
```

### Components

1. **`target`** — resolves `--org/--user/--repos[-file]` into a concrete repo list.

2. **`discover`** — finds hidden commit SHAs behind a `Discoverer` interface, tiered, all keyless:
   - **`archive-clickhouse`** (primary): queries the public ClickHouse `github_events` dataset
     (GH Archive loaded into a read-only, no-auth public instance) for the target's
     `PushEvent`s; extracts `before` SHAs from force-pushes, including the "zero-commit push"
     signal. Fast. Risk: third-party, freshness can lag.
   - **`archive-files`** (durable fallback): streams `data.gharchive.org` hourly gzipped JSON
     for a bounded recent window and filters for the target org/repo without storing the whole
     file. Canonical, stable, keyless; slower / bandwidth-heavy.
   - **`bruteforce`** (last resort, CFOR): enumerates short-SHA prefixes (≥4 chars) against the
     repo's keyless web commit endpoint to surface dangling objects when no archive hit exists.
   - **Runner** tries clickhouse → files → bruteforce, merging unique SHAs.

3. **`fetch`** — given `(repo, sha)`, retrieves the dangling commit + patch via the keyless web
   endpoint `https://github.com/{owner}/{repo}/commit/{sha}.patch` (uses a PAT/API path when
   tokens are supplied, for speed). Returns the raw patch for detection.

4. **`detect`** — shells out to **TruffleHog** over the fetched objects and parses its JSON.
   TruffleHog is an external runtime binary discovered on `PATH` (documented prerequisite).

5. **`validate`** — uses TruffleHog `--results=verified` to keep only live-key hits, fronted by
   a **content-addressed verification cache** so an identical secret recovered from many
   commits is verified once (fixes the redundant-revalidation waste).

6. **`correlate`** — dedups and enriches. Secret-level dedup keyed by normalized secret value;
   each logical secret carries an `occurrences[]` list (every repo/commit/author/date) plus
   derived `first_seen`, `last_seen`, `distinct_authors`.

7. **`report`** — emits JSON (machine-readable) and a ranked human table sorted by blast-radius
   score, with each finding showing *why* it ranked where it did.

### Cross-cutting: `githubclient` (the load-bearing piece)

A shared client every API/web-touching stage funnels through.

- **Optional token pool.** Zero or more PATs. Tracks per-token, per-resource-class budgets
  (REST core, Search, GraphQL are independent) from `X-RateLimit-*` headers. Keyless mode
  tracks IP-based throttling instead.
- **Scheduler.** Picks the least-throttled token/path for each request; queues when exhausted;
  releases on `X-RateLimit-Reset`.
- **Secondary-limit handling (critical).** A `403`/`429` with `Retry-After` or a secondary-limit
  body is treated as **throttle, not failure** — exponential backoff with jitter, request
  requeued, never silently dropped or miscounted as "not found"/"unverified." (Directly fixes
  the TruffleHog #3658-class false-negative-under-load bug.)
- **Bounded concurrency.** Worker pool sized to token count (or a conservative default in
  keyless mode). Brute-force discovery gets a configurable cap so it can't starve other stages.

## Blast-Radius Scoring

A transparent ordering signal (NOT a fake CVSS). Combines:
- `verified` (dominant weight: a confirmed-live key outranks everything unverified)
- secret-type severity (org-admin PAT / AWS root ≫ read-only SaaS token)
- repo prominence (stars / forks / archived flag)
- spread (distinct authors / repos the same secret touched)

Weights live in a config file so the community can tune them. Each finding's score is
explainable — the report shows the contributing factors.

## Data Shapes (illustrative)

```
Finding {
  secret_type: string
  verified:    bool
  score:       float
  occurrences: [ { repo, sha, author_name, author_email, committed_at, was_force_push } ]
  first_seen:  timestamp
  last_seen:   timestamp
  distinct_authors: int
}
```

## Error Handling

- Rate limits → throttle-and-requeue (never fatal, never silent drop). See `githubclient`.
- Missing TruffleHog binary → clear actionable error at startup, before any work.
- ClickHouse endpoint unavailable / stale → automatic fallback to archive-files, then bruteforce.
- A single repo/commit failing → logged, skipped, does not abort the run; surfaced in a summary.
- Network/transient errors → bounded retry with backoff; permanent failures collected and
  reported at the end rather than crashing mid-pipeline.

## Testing Strategy (TDD)

Every stage is an interface, so each mocks cleanly.

- **Unit:** each package against a faked dependency.
  - `discover` against canned ClickHouse rows + canned GH Archive JSON + a mock commit endpoint.
  - `githubclient` against an `httptest` server simulating rate-limit headers, 403 secondary
    limits, and resets — the backoff/requeue logic is the highest-risk code and gets the most
    coverage.
- **Golden-file:** `detect`/`report` parse a checked-in sample of TruffleHog JSON and assert
  the normalized findings, so we're resilient to TruffleHog output drift.
- **Integration (opt-in, build-tagged):** against a disposable test org with a deliberately
  force-pushed, self-issued, revocable token — real end-to-end on real GitHub. Manual / CI-gated,
  never in default `go test`.
- **No live-secret fixtures in the repo.** Fixtures use synthetic / revoked credentials only.

## Project Layout

```
revenant/
  cmd/revenant/          main, CLI wiring (cobra)
  internal/target/       target resolution
  internal/discover/     clickhouse + files + bruteforce backends behind Discoverer
  internal/fetch/        dangling-commit retrieval (keyless web + optional API)
  internal/detect/       trufflehog adapter + JSON parse
  internal/validate/     verification cache
  internal/correlate/    dedup + enrichment + scoring
  internal/report/       json + table renderers
  internal/githubclient/ token pool + scheduler   ← most-tested
  testdata/              golden files, canned archive rows
```

## CLI Shape

```
revenant --org acme                          # keyless, zero config
revenant --org acme --tokens tokens.txt      # faster: parallelize across PATs
revenant --repos a/b,a/c                      # explicit repos, brute-force discovery
revenant --user bob --min-score 50            # only high-blast-radius findings, table out
revenant --org acme -o findings.json          # machine-readable output
```

## Dependencies (deliberately thin)

- `cobra` — CLI.
- Standard library for HTTP, gzip streaming (GH Archive files), JSON.
- ClickHouse access via its keyless HTTP query interface (no heavy driver required).
- **TruffleHog** — external runtime binary on `PATH` (documented prerequisite), not a Go import.

## Open Questions / Future

- Name ("Revenant") — final or change.
- Possible future: internet-wide mode, non-GitHub hosts, real-time monitoring daemon — all
  explicitly deferred.
