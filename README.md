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

- **Scans everything in one pass** — each repo's **reachable history** *and* its
  **deleted/force-pushed commits**, plus **gists**, merged into one deduped report with a
  `SOURCE` tag per finding (`history` / `deleted` / `gist` / `dork`). `--no-history` /
  `--no-deleted` / `--no-gists` narrow it; `--verified-only` shows only live secrets.
- **Footprint discovery** — a user's gists are scanned by default; `--members` also enumerates
  an org's members and scans their personal repos and gists.
- **GitHub-wide dorking** — `--dork` searches *all* of GitHub (Code Search) for the target's
  leaks using a parameterized dork corpus, scanning each matched file (`SOURCE=dork`). Add
  `--domain acme.com`, supply `--dork-file`, or cap with `--dork-max`. Requires `--tokens`.
- **Live-key intelligence** — `--analyze` enumerates what a *verified* GitHub token can actually
  do (identity + scopes, e.g. `user:bob; scopes: repo, workflow, admin:org`), printed in a
  "Key intelligence" section. Turns "it's live" into blast radius.
- **Keyless by default** — `revenant --org acme` runs with no signup, no API keys, no
  subscription (waybackurls/gau ergonomics). A GitHub PAT is optional and only adds speed.
- **Tiered discovery** — the repo **activity log** (`force_push`/`branch_deletion`
  entries carry the overwritten `before` SHA — precise and immediate) → **Events API**
  (keyless fallback) → optional CFOR short-SHA brute-force (`--bruteforce`).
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
| `--bruteforce` | Also brute-force short SHAs (slow keyless fallback; off by default) |
| `--no-history` | Skip scanning each repo's reachable history |
| `--no-deleted` | Skip mining deleted/force-pushed commits |
| `--verified-only` | Report only secrets confirmed live |
| `--members` | Also enumerate org members and scan their personal repos + gists |
| `--no-gists` | Skip scanning gists (on by default) |
| `--dork` | Search all of GitHub for the target's leaks (requires `--tokens`) |
| `--domain` | Extra dork search term (e.g. a company domain) |
| `--dork-file` | Custom dork templates (`{term}`/`{domain}`); overrides built-in corpus |
| `--dork-max` | Cap on total dork hits scanned (default 200) |
| `--analyze` | Enumerate capabilities of verified keys (GitHub tokens) |
| `-o, --output` | Write JSON findings to a file |

> **Tokens:** the activity-log tier (the precise, immediate one) needs a token with repo
> read access — pass any free PAT via `--tokens`. Without a token, discovery falls back to
> the slower keyless Events API and `--bruteforce`.

## How it works

```
target → discover → fetch → detect → validate → correlate → report
```

1. **Discover** deleted commits: read the repo activity log for `force_push` /
   `branch_deletion` entries and take their `before` SHA (the now-unreachable commit);
   fall back to the Events API, or `--bruteforce` short-SHA probing.
2. **Fetch** each dangling commit via the GitHub commits API (resolves commits by SHA
   even when they're unreachable from any branch).
3. **Detect** secrets with TruffleHog over the recovered diff.
4. **Validate** each unique secret once — is it still live?
5. **Correlate** + score, then **report** as a ranked table or JSON.

## Limitations (v1)

- **Recent-history window.** The activity log and Events API cover roughly the last ~90 days
  / a few hundred events per repo. Older force-pushes need a GH Archive / BigQuery backfill,
  which is out of scope for the keyless default (the `archive-files` parser exists behind an
  interface for a future downloader).
- **Serial execution.** Repos and commits are processed one at a time. Large targets will be
  slow; concurrency is planned.
- **Brute-force is a slow opt-in fallback.** `--bruteforce` short-SHA probing is rate-limited
  by GitHub and capped (4096 probes/repo). Prefer a token + the activity tier for real coverage.

## Contributing

Issues and PRs welcome. Please keep changes test-covered (`go test ./...`) and gofmt-clean;
CI enforces both. Use only synthetic or revoked credentials in fixtures — never commit a live
secret.

## Legal

For authorized security testing and your own assets only. You are responsible for complying
with the terms of service of any platform you target and with applicable law.

## License

[GNU GPL v3](LICENSE) © Revenant contributors.
