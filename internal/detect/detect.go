// Package detect runs TruffleHog over fetched patches and parses candidate secrets.
package detect

import (
	"context"
	"encoding/json"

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

// Detect scans one commit's patch and returns candidate secrets, threading the
// supplied occurrence onto each. (patch is accepted for the production path that
// writes it to a temp dir; the Scanner abstracts that for tests.)
func (d *Detector) Detect(ctx context.Context, repo model.RepoRef, sha string, patch []byte, occ model.Occurrence) ([]model.Candidate, error) {
	lines, err := d.s.Scan(ctx, sha, false)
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
