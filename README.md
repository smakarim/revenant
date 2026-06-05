# Revenant

> Find the secrets they thought they deleted.

[![CI](https://github.com/smakarim/revenant/actions/workflows/ci.yml/badge.svg)](https://github.com/smakarim/revenant/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/smakarim/revenant)](https://goreportcard.com/report/github.com/smakarim/revenant)

Revenant recovers **deleted, force-pushed, and dangling commits** from a targeted
GitHub org, user, or repo list — commits the developer believes are gone — scans
them with [TruffleHog](https://github.com/trufflesecurity/trufflehog), confirms which
secrets are still **live**, deduplicates them, correlates each back to the leaking
developer, and ranks findings by a transparent blast-radius score.

Revoking-and-deleting is **not** remediation: GitHub keeps the commit objects, and the
credential stays reachable until it is actually rotated. Revenant finds exactly those.

## Why

The mainstream secret scanners (TruffleHog, Gitleaks, GitHound) are excellent at scanning
the *current* state of repos you point them at. The deleted/force-pushed surface is proven
high-value (force-push leaks have paid out tens of thousands in bounties) yet remains
fragmented across slow, fiddly, credential-heavy tooling. Revenant makes that surface a
single zero-config command.

## Features

- **Keyless by default** — `revenant --org acme` runs with no signup, no API keys, no
  subscription (waybackurls/gau ergonomics). A GitHub PAT is optional and only adds speed.
- **Tiered discovery** — public ClickHouse `github_events` archive → CFOR short-SHA
  brute-force. (A GH Archive file backend exists behind an interface; see Limitations.)
- **Live verification** — wraps TruffleHog's verified detectors; each unique secret is
  verified exactly once (content-addressed cache).
- **Developer correlation** — every finding is tied back to `org → repo → commit → author`,
  with first/last-seen and distinct-author spread.
- **Blast-radius ranking** — transparent, tunable scoring (verified status × secret-type
  severity × spread) so you triage the org-admin PAT before the read-only token.
- **Rate-limit resilient** — the shared HTTP client treats `403`/secondary-limit responses
  as *throttle, not failure*, with adaptive backoff and round-robin across multiple PATs.

## Install

Requires **Go 1.22+** and [TruffleHog](https://github.com/trufflesecurity/trufflehog) on your `PATH`.

```bash
go install github.com/smakarim/revenant/cmd/revenant@latest
```

Or build from source:

```bash
git clone https://github.com/smakarim/revenant
cd revenant
go build -o revenant ./cmd/revenant
```

## Usage

```bash
revenant --org acme                     # keyless, zero config
revenant --org acme --tokens t1,t2      # faster: parallelize across PATs
revenant --repos acme/web,acme/api      # explicit repos (brute-force discovery)
revenant --user bob --min-score 50      # only high-blast-radius findings
revenant --org acme -o findings.json    # machine-readable JSON output
```

### Example output

```
SCORE  TYPE    STATUS      AUTHORS  FIRST_COMMIT
172    AWS     VERIFIED    2        deadbeef
60     GitHub  VERIFIED    1        0a1b2c3d
22     Stripe  unverified  1        feedface
```

### Flags

| Flag | Description |
|------|-------------|
| `--org` | Target organization (all its repos) |
| `--user` | Target user (all their repos) |
| `--repos` | Explicit `owner/name` repos, comma-separated |
| `--repos-file` | File of newline-delimited `owner/name` repos |
| `--tokens` | Optional GitHub PAT(s), comma-separated — speed only |
| `--min-score` | Hide findings below this blast-radius score |
| `-o, --output` | Write JSON findings to a file |

## How it works

```
target → discover → fetch → detect → validate → correlate → report
```

1. **Discover** deleted commits: public ClickHouse `github_events`, then CFOR short-SHA
   brute-force against the keyless commit endpoint.
2. **Fetch** each dangling commit via the keyless `.patch` web endpoint (resolves even
   for "deleted" commits).
3. **Detect** secrets with TruffleHog over the staged patch.
4. **Validate** each unique secret once — is it still live?
5. **Correlate** + score, then **report** as a ranked table or JSON.

## Limitations (v1)

- **Serial execution.** Repos, commits, and brute-force probes are processed one at a time.
  Large targets will be slow; concurrency is planned.
- **Brute-force is a capped best-effort fallback.** Keyless short-SHA probing is rate-limited
  by GitHub and capped (default 4096 probes/repo). For real coverage, rely on the ClickHouse
  archive tier and/or pass `--tokens`.
- **GH Archive file backend is not wired in v1.** The `archive-files` parser exists behind an
  interface but has no production downloader yet; discovery uses ClickHouse + brute-force.

## Contributing

Issues and PRs welcome. Please keep changes test-covered (`go test ./...`) and gofmt-clean;
CI enforces both. Use only synthetic or revoked credentials in fixtures — never commit a live
secret.

## Legal

For authorized security testing and your own assets only. You are responsible for complying
with the terms of service of any platform you target and with applicable law.

## License

[GNU GPL v3](LICENSE) © Revenant contributors.
