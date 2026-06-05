// Package discover finds deleted/dangling commit SHAs for a repo via tiered backends.
package discover

import (
	"context"

	"github.com/abdulkarim/revenant/internal/model"
)

// Discoverer is one discovery backend (clickhouse, archive-files, bruteforce).
type Discoverer interface {
	Discover(ctx context.Context, repo model.RepoRef) ([]model.HiddenCommit, error)
}

// Runner queries backends in order and merges unique SHAs. A backend error is
// logged-by-caller-convention (returned nil here) and skipped, never fatal.
type Runner struct {
	backends []Discoverer
}

// NewRunner builds a Runner from backends in priority order.
func NewRunner(backends ...Discoverer) *Runner {
	return &Runner{backends: backends}
}

// Run executes every backend and returns commits deduped by SHA (first source wins).
func (r *Runner) Run(ctx context.Context, repo model.RepoRef) ([]model.HiddenCommit, error) {
	seen := map[string]bool{}
	var out []model.HiddenCommit
	for _, b := range r.backends {
		commits, err := b.Discover(ctx, repo)
		if err != nil {
			continue
		}
		for _, c := range commits {
			if seen[c.SHA] {
				continue
			}
			seen[c.SHA] = true
			out = append(out, c)
		}
	}
	return out, nil
}
