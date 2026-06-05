package main

import (
	"context"
	"testing"

	"github.com/smakarim/revenant/internal/detect"
	"github.com/smakarim/revenant/internal/githubclient"
	"github.com/smakarim/revenant/internal/model"
)

type fakeScanner struct{ cands []model.Candidate }

func (f fakeScanner) Scan(_ context.Context, _ model.RepoRef) ([]model.Candidate, error) {
	return f.cands, nil
}

func TestRunPipelineMergesScanners(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	s1 := fakeScanner{cands: []model.Candidate{{SecretType: "AWS", Raw: "AKIA1", Verified: false,
		Occurrence: model.Occurrence{Repo: repo, SHA: "h", Source: "history"}}}}
	s2 := fakeScanner{cands: []model.Candidate{{SecretType: "AWS", Raw: "AKIA1", Verified: true,
		Occurrence: model.Occurrence{Repo: repo, SHA: "d", Source: "deleted"}}}}

	findings, err := runPipeline(context.Background(), []model.RepoRef{repo}, []scanner{s1, s2}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].SecretType != "AWS" || !findings[0].Verified {
		t.Fatalf("merge failed: %+v", findings)
	}
	if len(findings[0].Occurrences) != 2 {
		t.Fatalf("want 2 occurrences, got %d", len(findings[0].Occurrences))
	}
}

func TestBuildScannersSelection(t *testing.T) {
	client := githubclient.New(githubclient.Config{})
	fs := detect.ExecScanner{}
	if n := len(buildScanners(runConfig{}, client, fs)); n != 2 {
		t.Fatalf("default = %d scanners, want 2 (deleted+history)", n)
	}
	if n := len(buildScanners(runConfig{noHistory: true}, client, fs)); n != 1 {
		t.Fatalf("no-history = %d, want 1", n)
	}
	if n := len(buildScanners(runConfig{noHistory: true, noDeleted: true}, client, fs)); n != 0 {
		t.Fatalf("both-off = %d, want 0 (gists handled separately)", n)
	}
}

func TestFilterVerified(t *testing.T) {
	in := []model.Finding{{SecretType: "AWS", Verified: true}, {SecretType: "Slack", Verified: false}}
	out := filterVerified(in)
	if len(out) != 1 || out[0].SecretType != "AWS" {
		t.Fatalf("got %+v", out)
	}
}
