package main

import (
	"context"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

func TestPipelineEndToEndWithFakes(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	deps := pipelineDeps{
		resolve: func(_ context.Context) ([]model.RepoRef, error) {
			return []model.RepoRef{repo}, nil
		},
		discover: func(_ context.Context, r model.RepoRef) ([]model.HiddenCommit, error) {
			return []model.HiddenCommit{{Repo: r, SHA: "deadbeef"}}, nil
		},
		detect: func(_ context.Context, r model.RepoRef, c model.HiddenCommit) ([]model.Candidate, error) {
			return []model.Candidate{{
				SecretType: "AWS", Raw: "AKIA1", Verified: true, Repo: r, SHA: c.SHA,
				Occurrence: model.Occurrence{Repo: r, SHA: c.SHA, AuthorEmail: "jane@acme.io"},
			}}, nil
		},
	}
	findings, err := runPipeline(context.Background(), deps)
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].SecretType != "AWS" || !findings[0].Verified {
		t.Fatalf("unexpected findings: %+v", findings)
	}
}
