package scan

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/smakarim/revenant/internal/model"
)

// gitScanner runs `trufflehog git <url>` and returns its raw JSON output lines.
// Injected for testing; the production impl is ExecGitScanner.
type gitScanner interface {
	ScanGit(ctx context.Context, repoURL string) ([][]byte, error)
}

// HistoryScanner scans a repo's full reachable history via TruffleHog and maps the
// results to candidates. TruffleHog clones, walks every commit, detects, and
// verifies in one shot, so Verified comes straight from its output.
type HistoryScanner struct {
	Git   gitScanner
	Token string // clone auth; "" = keyless
}

type thGitResult struct {
	DetectorName   string `json:"DetectorName"`
	Raw            string `json:"Raw"`
	Verified       bool   `json:"Verified"`
	SourceMetadata struct {
		Data struct {
			Git struct {
				Commit    string `json:"commit"`
				File      string `json:"file"`
				Email     string `json:"email"`
				Timestamp string `json:"timestamp"`
			} `json:"Git"`
		} `json:"Data"`
	} `json:"SourceMetadata"`
}

// cloneURL builds the HTTPS clone URL, embedding the token when present. GitHub
// PAT auth over HTTPS needs a username, so the token goes in the password position
// behind the conventional "x-access-token" user, since a bare "<token>@host" makes git
// treat the token as a username with no password and the clone fails.
func cloneURL(repo model.RepoRef, token string) string {
	if token != "" {
		return "https://x-access-token:" + token + "@github.com/" + repo.Owner + "/" + repo.Name + ".git"
	}
	return "https://github.com/" + repo.Owner + "/" + repo.Name + ".git"
}

// Scan runs TruffleHog over the repo's history and returns candidates tagged
// Source="history".
func (h *HistoryScanner) Scan(ctx context.Context, repo model.RepoRef) ([]model.Candidate, error) {
	lines, err := h.Git.ScanGit(ctx, cloneURL(repo, h.Token))
	if err != nil {
		return nil, err
	}
	return candidatesFromGitLines(lines, repo, "history"), nil
}

// candidatesFromGitLines maps raw `trufflehog git` JSON lines into candidates,
// attaching the given repo and source to each occurrence. Shared by HistoryScanner
// and GistScanner.
func candidatesFromGitLines(lines [][]byte, repo model.RepoRef, source string) []model.Candidate {
	var out []model.Candidate
	for _, line := range lines {
		var r thGitResult
		if err := json.Unmarshal(line, &r); err != nil {
			continue
		}
		if r.Raw == "" || r.DetectorName == "" {
			continue
		}
		g := r.SourceMetadata.Data.Git
		name, email := parseAuthor(g.Email)
		occ := model.Occurrence{
			Repo:        repo,
			SHA:         g.Commit,
			AuthorName:  name,
			AuthorEmail: email,
			CommittedAt: parseGitTime(g.Timestamp),
			Source:      source,
		}
		out = append(out, model.Candidate{
			SecretType: r.DetectorName,
			Raw:        r.Raw,
			Verified:   r.Verified,
			Repo:       repo,
			SHA:        g.Commit,
			Occurrence: occ,
		})
	}
	return out
}

// parseAuthor splits "Name <email>" into parts; a bare string is treated as email.
func parseAuthor(s string) (name, email string) {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "<"); i >= 0 {
		return strings.TrimSpace(s[:i]), strings.Trim(strings.TrimSpace(s[i:]), "<>")
	}
	return "", s
}

// parseGitTime parses TruffleHog's git timestamp leniently.
func parseGitTime(s string) time.Time {
	for _, layout := range []string{"2006-01-02 15:04:05 -0700", time.RFC3339} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t
		}
	}
	return time.Time{}
}

// ExecGitScanner is the production gitScanner that shells out to trufflehog.
type ExecGitScanner struct {
	Binary string // defaults to "trufflehog"
}

// ScanGit runs `trufflehog git <url> --json` (verification on by default) and
// returns stdout split into non-empty JSON lines.
func (e ExecGitScanner) ScanGit(ctx context.Context, repoURL string) ([][]byte, error) {
	bin := e.Binary
	if bin == "" {
		bin = "trufflehog"
	}
	cmd := exec.CommandContext(ctx, bin, "git", repoURL, "--json")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("trufflehog git: %w (%s)", err, stderr.String())
	}
	var lines [][]byte
	for _, l := range bytes.Split(stdout.Bytes(), []byte("\n")) {
		if len(bytes.TrimSpace(l)) > 0 {
			lines = append(lines, l)
		}
	}
	return lines, nil
}
