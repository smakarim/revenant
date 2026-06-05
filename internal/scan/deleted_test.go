package scan

import (
	"context"
	"testing"

	"github.com/smakarim/revenant/internal/fetch"
	"github.com/smakarim/revenant/internal/model"
)

type fakeSource struct{ commits []model.HiddenCommit }

func (f fakeSource) Run(_ context.Context, _ model.RepoRef) ([]model.HiddenCommit, error) {
	return f.commits, nil
}

type fakeFetcher struct{ res fetch.Result }

func (f fakeFetcher) Fetch(_ context.Context, _ model.RepoRef, _ string) (fetch.Result, error) {
	return f.res, nil
}

type fakeDetector struct{ cands []model.Candidate }

func (f fakeDetector) Detect(_ context.Context, _ model.RepoRef, _ string, _ []byte, occ model.Occurrence) ([]model.Candidate, error) {
	out := make([]model.Candidate, len(f.cands))
	for i, c := range f.cands {
		c.Occurrence = occ
		out[i] = c
	}
	return out, nil
}

func TestDeletedScannerTagsSourceAndVerifies(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	ds := &DeletedScanner{
		Source:   fakeSource{commits: []model.HiddenCommit{{Repo: repo, SHA: "dead", WasForcePush: true}}},
		Fetcher:  fakeFetcher{res: fetch.Result{Patch: []byte("p"), Occurrence: model.Occurrence{Repo: repo, SHA: "dead"}}},
		Detector: fakeDetector{cands: []model.Candidate{{SecretType: "AWS", Raw: "AKIA1"}}},
		Verifier: func(_ context.Context, _ model.Candidate) (bool, error) { return true, nil },
	}
	got, err := ds.Scan(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 candidate, got %d", len(got))
	}
	c := got[0]
	if c.Occurrence.Source != "deleted" {
		t.Fatalf("source = %q", c.Occurrence.Source)
	}
	if !c.Occurrence.WasForcePush {
		t.Fatal("expected WasForcePush threaded from discovery")
	}
	if !c.Verified {
		t.Fatal("expected verified")
	}
}
