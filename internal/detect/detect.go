// Package detect runs TruffleHog over fetched patches and parses candidate secrets.
package detect

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/abdulkarim/revenant/internal/model"
)

// Scanner runs TruffleHog over a directory and returns its raw JSON output lines.
// verify toggles credential verification (detect calls with verify=false — that's
// validate's job, deduped). Injected for tests.
type Scanner interface {
	Scan(ctx context.Context, dir string, verify bool) ([][]byte, error)
}

// Detector wraps a Scanner and maps its output to model.Candidate.
type Detector struct{ s Scanner }

// New builds a Detector.
func New(s Scanner) *Detector { return &Detector{s: s} }

type thResult struct {
	DetectorName string `json:"DetectorName"`
	Raw          string `json:"Raw"`
	Verified     bool   `json:"Verified"`
}

// Detect stages the commit patch into a temp directory and runs the Scanner over
// it, returning candidate secrets with the supplied occurrence threaded on.
func (d *Detector) Detect(ctx context.Context, repo model.RepoRef, sha string, patch []byte, occ model.Occurrence) ([]model.Candidate, error) {
	dir, err := os.MkdirTemp("", "revenant-detect-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, sha+".patch"), patch, 0o600); err != nil {
		return nil, err
	}
	lines, err := d.s.Scan(ctx, dir, false)
	if err != nil {
		return nil, err
	}
	var out []model.Candidate
	for _, line := range lines {
		var r thResult
		if err := json.Unmarshal(line, &r); err != nil {
			continue
		}
		if r.Raw == "" || r.DetectorName == "" {
			continue
		}
		out = append(out, model.Candidate{
			SecretType: r.DetectorName,
			Raw:        r.Raw,
			Repo:       repo,
			SHA:        sha,
			Occurrence: occ,
		})
	}
	return out, nil
}

// ExecScanner is the production Scanner that shells out to the trufflehog binary.
type ExecScanner struct {
	Binary string // defaults to "trufflehog"
}

// Scan runs trufflehog filesystem over dir, returning stdout split into JSON lines.
func (e ExecScanner) Scan(ctx context.Context, dir string, verify bool) ([][]byte, error) {
	bin := e.Binary
	if bin == "" {
		bin = "trufflehog"
	}
	args := []string{"filesystem", dir, "--json"}
	if !verify {
		args = append(args, "--no-verification")
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("trufflehog: %w (%s)", err, stderr.String())
	}
	var lines [][]byte
	for _, l := range bytes.Split(stdout.Bytes(), []byte("\n")) {
		if len(bytes.TrimSpace(l)) > 0 {
			lines = append(lines, l)
		}
	}
	return lines, nil
}
