# Revenant

Find the secrets they thought they deleted.

Revenant recovers deleted, force-pushed, and dangling commits from a targeted
GitHub org/user/repo-list, scans them with TruffleHog, confirms which secrets are
still **live**, dedups them, correlates each back to the leaking developer, and
ranks findings by blast-radius score.

## Install

- Go 1.22+
- [TruffleHog](https://github.com/trufflesecurity/trufflehog) on your `PATH`

    go build -o revenant ./cmd/revenant

## Usage

    revenant --org acme                     # keyless, zero config
    revenant --org acme --tokens t1,t2      # faster: parallelize across PATs
    revenant --repos acme/web,acme/api      # explicit repos (brute-force discovery)
    revenant --user bob --min-score 50      # only high-blast-radius findings
    revenant --org acme -o findings.json    # machine-readable output

Keyless by default (waybackurls/gau ergonomics). A GitHub PAT is optional and only
speeds things up. No BigQuery, no subscriptions.

## How it works

1. **Discover** deleted commits: public ClickHouse `github_events` then CFOR short-SHA
   brute-force (a GH Archive file backend is available behind an interface).
2. **Fetch** each dangling commit via the keyless `.patch` web endpoint.
3. **Detect** secrets with TruffleHog.
4. **Validate** each unique secret once (is it still live?).
5. **Correlate** + score, then report.

## v1 limitations

- **Serial execution.** Repos, commits, and brute-force probes are processed one at a
  time. Large targets will be slow; concurrency is planned.
- **Brute-force is a capped best-effort fallback.** Keyless short-SHA probing is rate-limited
  by GitHub and capped (default 4096 probes/repo). For real coverage, rely on the ClickHouse
  archive tier and/or pass `--tokens`.
- **GH Archive file backend is not wired in v1.** The `archive-files` parser exists behind an
  interface but has no production downloader yet; discovery uses ClickHouse + brute-force.
