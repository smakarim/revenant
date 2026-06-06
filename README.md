# Revenant

Recover deleted and force-pushed GitHub commits and scan them for live secrets.

[![CI](https://github.com/smakarim/revenant/actions/workflows/ci.yml/badge.svg)](https://github.com/smakarim/revenant/actions/workflows/ci.yml)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/smakarim/revenant)](https://goreportcard.com/report/github.com/smakarim/revenant)

Revenant finds secrets in commits that are no longer reachable from any branch: deleted
commits, force-pushed history, and dangling objects. In the same run it also scans a repo's
reachable history, public gists, and, optionally, the whole of GitHub through code search.
Every candidate is verified with [TruffleHog](https://github.com/trufflesecurity/trufflehog),
deduplicated, attributed to the author who committed it, and ranked by a blast-radius score.

Revoking a leaked credential without rotating it is not enough. GitHub keeps the commit
objects, so the secret stays reachable by its SHA. Revenant is built to find those.

Built and maintained by [smakarim](https://github.com/smakarim).

## Why

TruffleHog, Gitleaks, and GitHound scan the current state of repositories you already know
about. The deleted and force-pushed surface, where credentials get "removed" and forgotten,
is not covered by those tools. Revenant targets that surface and folds the ordinary history
scan into the same run, so you do not have to stitch several tools together.

## How Revenant compares

Revenant is a reconnaissance and orchestration layer. It uses TruffleHog as its detection and
verification engine and adds the surfaces and correlation that the tools below do not combine
on their own. The table reflects each tool's documented, out-of-the-box behavior.

| Capability | Revenant | TruffleHog | Gitleaks | GitHound | GitDorker |
|---|---|---|---|---|---|
| Reachable git history scan | Yes | Yes | Yes | Yes | No |
| Deleted / force-pushed commit recovery | Yes | Yes (1) | No | No | No |
| Live secret verification | Yes (2) | Yes | No | No | No |
| GitHub-wide code-search dorking | Yes | No | No | Yes | Yes |
| Gist scanning | Yes | Yes | No | Yes | No |
| Org member footprint enumeration | Yes | Partial | No | No | No |
| Key scope / permission analysis | Yes (GitHub) | Yes | No | No | No |
| Developer correlation and blast-radius ranking | Yes | No | No | No | No |

1. TruffleHog recovers deleted and private commits with its experimental
   `github-experimental --object-discovery` mode. Revenant instead reads the repository
   activity log, which is immediate and does not brute-force commit hashes.
2. Revenant does not reimplement detection. It runs TruffleHog for detection and verification,
   so its value is breadth and correlation rather than better detectors: reachable history,
   deleted commits, gists, and code-search dorking in one pass, deduplicated, attributed to the
   author, and ranked.

## Features

- Scans reachable history, deleted and force-pushed commits, and gists in one run. Every
  finding carries a SOURCE tag (history, deleted, gist, or dork).
- Discovers a wider footprint: a user's gists by default, and with `--members` an org's
  members along with their personal repos and gists.
- GitHub-wide dorking (`--dork`) searches all of GitHub with a code-search dork corpus and
  scans each matching file. A custom dork file and a domain term are supported.
- Live-key intelligence (`--analyze`) reports a verified GitHub token's identity and scopes,
  so you know what the key can actually do.
- Verifies each secret with TruffleHog and caches the result, so a repeated secret is checked
  once.
- Attributes every finding to org, repo, commit, and author, with first and last seen.
- Ranks findings by a transparent score based on verified status, secret type, and spread.
- Handles GitHub rate limits with adaptive backoff and rotation across multiple tokens.

## Install

Requires Go 1.22 or newer and TruffleHog on your PATH.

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
revenant --org acme --tokens TOKEN
revenant --user bob --tokens TOKEN --min-score 50
revenant --repos acme/web,acme/api --tokens TOKEN
revenant --org acme --tokens TOKEN -o findings.json
revenant --org acme --tokens TOKEN --dork --analyze --verified-only
```

A token is recommended. The activity log used to find deleted commits needs an authenticated
request, and code search requires one. Any free personal access token works. Without a token,
discovery falls back to the slower public Events API.

### Example output

```
SCORE  TYPE    STATUS      SOURCE   AUTHORS  FIRST_COMMIT
172    AWS     VERIFIED    deleted  2        03e0f0f5d25c
60     Github  VERIFIED    history  1        32eaf5a4af9e
22     Stripe  unverified  gist     1        a1b2c3d4e5f6
```

With `--analyze`, verified GitHub tokens get a Key intelligence section:

```
Key intelligence:
  [Github] user:bob; scopes: repo, workflow, admin:org
```

### Flags

| Flag | Description |
|------|-------------|
| `--org` | Target organization (all of its repos) |
| `--user` | Target user (all of their repos) |
| `--repos` | Explicit `owner/name` repos, comma-separated |
| `--repos-file` | File of newline-delimited `owner/name` repos |
| `--tokens` | GitHub personal access tokens, comma-separated |
| `--min-score` | Hide findings below this blast-radius score |
| `--no-history` | Skip scanning each repo's reachable history |
| `--no-deleted` | Skip mining deleted and force-pushed commits |
| `--no-gists` | Skip scanning gists (on by default) |
| `--members` | Enumerate org members and scan their personal repos and gists |
| `--bruteforce` | Brute-force short SHAs (slow keyless fallback; off by default) |
| `--dork` | Search all of GitHub for the target's leaks (requires `--tokens`) |
| `--domain` | Extra dork search term, such as a company domain |
| `--dork-file` | Custom dork templates using `{term}` and `{domain}` |
| `--dork-max` | Cap on total dork hits scanned (default 200) |
| `--analyze` | Report capabilities of verified keys (GitHub tokens) |
| `--verified-only` | Report only secrets confirmed live |
| `--concurrency` | Max repos/gists/dork-hits scanned in parallel (default 8) |
| `-o, --output` | Write JSON findings to a file |

## How it works

```
target -> discover -> fetch -> detect -> validate -> correlate -> report
```

1. Discover deleted commits from the repo activity log. `force_push` and `branch_deletion`
   entries carry the overwritten `before` SHA. Discovery falls back to the Events API, or to
   short-SHA probing with `--bruteforce`.
2. Fetch each commit through the GitHub commits API, which resolves commits by SHA even when
   they are unreachable from any branch.
3. Detect secrets with TruffleHog over the recovered diff, as well as over reachable history,
   gists, and dork hits.
4. Validate each unique secret once to check whether it is still live.
5. Correlate, score, and report the results as a ranked table or as JSON.

## Limitations

- Recent window. The activity log and Events API cover roughly the last 90 days and a few
  hundred events per repo. Older force-pushes would need a GH Archive backfill, which is not
  built yet (the parser exists behind an interface for it).
- Repos, gists, and dork hits scan concurrently (default 8 workers; tune with `--concurrency`).
  Brute-force probing within a single repo is still serial, since it is a rate-limited, opt-in
  fallback. On a single token, high concurrency can cause GitHub to throttle and occasionally
  skip requests; pass several `--tokens` or lower `--concurrency` for maximum completeness.
- Brute-force is a slow, opt-in fallback. It is rate-limited by GitHub and capped per repo.
  Prefer a token and the activity tier.
- Live-key intelligence covers GitHub tokens. Other key types are not analyzed yet.

## Contributing

Issues and pull requests are welcome. Keep changes covered by tests (`go test ./...`) and
gofmt-clean; CI enforces both. Use only synthetic or revoked credentials in test fixtures.

## Acknowledgments

Revenant was designed and built in collaboration with Claude (Anthropic), credited as a
co-author throughout the commit history via `Co-authored-by` trailers.

## Legal

For authorized security testing and assets you own or are permitted to test. You are
responsible for complying with the terms of service of any platform you target and with
applicable law.

## License

GNU GPL v3. See [LICENSE](LICENSE).
