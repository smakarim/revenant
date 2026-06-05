// Package scan unifies per-repo secret sources behind one interface so the same
// dedup/correlate/report backend serves reachable-history and deleted-commit scans.
package scan

import (
	"context"

	"github.com/smakarim/revenant/internal/model"
)

// RepoScanner produces candidate secrets for a single repository.
type RepoScanner interface {
	Scan(ctx context.Context, repo model.RepoRef) ([]model.Candidate, error)
}
