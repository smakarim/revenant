package scan

import (
	"context"

	"github.com/smakarim/revenant/internal/fetch"
	"github.com/smakarim/revenant/internal/model"
	"github.com/smakarim/revenant/internal/validate"
)

// The three collaborators the DeletedScanner needs (interfaces so tests fake them;
// satisfied by discover.Runner, fetch.Fetcher, detect.Detector respectively).
type commitSource interface {
	Run(ctx context.Context, repo model.RepoRef) ([]model.HiddenCommit, error)
}
type commitFetcher interface {
	Fetch(ctx context.Context, repo model.RepoRef, sha string) (fetch.Result, error)
}
type commitDetector interface {
	Detect(ctx context.Context, repo model.RepoRef, sha string, patch []byte, occ model.Occurrence) ([]model.Candidate, error)
}

// DeletedScanner mines deleted/force-pushed commits: discover dangling SHAs, fetch
// each, detect secrets, verify. Candidates are tagged Source="deleted".
type DeletedScanner struct {
	Source   commitSource
	Fetcher  commitFetcher
	Detector commitDetector
	Verifier validate.Verifier
}

// Scan returns candidates from the repo's deleted commits.
func (d *DeletedScanner) Scan(ctx context.Context, repo model.RepoRef) ([]model.Candidate, error) {
	commits, err := d.Source.Run(ctx, repo)
	if err != nil {
		return nil, err
	}
	var all []model.Candidate
	for _, hc := range commits {
		res, err := d.Fetcher.Fetch(ctx, repo, hc.SHA)
		if err != nil {
			continue
		}
		res.Occurrence.WasForcePush = hc.WasForcePush
		res.Occurrence.Source = "deleted"
		cands, err := d.Detector.Detect(ctx, repo, hc.SHA, res.Patch, res.Occurrence)
		if err != nil {
			continue
		}
		cands, err = validate.Verify(ctx, cands, d.Verifier)
		if err != nil {
			continue
		}
		all = append(all, cands...)
	}
	return all, nil
}
