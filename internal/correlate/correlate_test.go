package correlate

import (
	"context"
	"testing"
	"time"

	"github.com/smakarim/revenant/internal/model"
)

func TestCorrelateAppliesGithubSeverity(t *testing.T) {
	repo := model.RepoRef{Owner: "a", Name: "b"}
	cands := []model.Candidate{
		{SecretType: "Github", Raw: "g", Verified: false,
			Occurrence: model.Occurrence{Repo: repo, SHA: "s"}},
	}
	got := Correlate(context.Background(), cands, DefaultWeights())
	if len(got) != 1 || got[0].Score < 50 {
		t.Fatalf("github type-severity bump not applied: %+v", got)
	}
}

func TestCorrelateGroupsAndScores(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	t1 := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2025, 3, 1, 0, 0, 0, 0, time.UTC)
	cands := []model.Candidate{
		{SecretType: "AWS", Raw: "AKIA1", Verified: true, Repo: repo, SHA: "a",
			Occurrence: model.Occurrence{Repo: repo, SHA: "a", AuthorEmail: "jane@acme.io", CommittedAt: t1}},
		{SecretType: "AWS", Raw: "AKIA1", Verified: true, Repo: repo, SHA: "b",
			Occurrence: model.Occurrence{Repo: repo, SHA: "b", AuthorEmail: "bob@acme.io", CommittedAt: t2}},
		{SecretType: "Stripe", Raw: "sk_2", Verified: false, Repo: repo, SHA: "c",
			Occurrence: model.Occurrence{Repo: repo, SHA: "c", AuthorEmail: "jane@acme.io", CommittedAt: t1}},
	}
	got := Correlate(context.Background(), cands, DefaultWeights())
	if len(got) != 2 {
		t.Fatalf("want 2 findings, got %d", len(got))
	}
	if got[0].SecretType != "AWS" {
		t.Fatalf("expected AWS ranked first, got %q", got[0].SecretType)
	}
	aws := got[0]
	if len(aws.Occurrences) != 2 || aws.DistinctAuthors != 2 {
		t.Fatalf("aws aggregation wrong: %+v", aws)
	}
	if !aws.FirstSeen.Equal(t1) || !aws.LastSeen.Equal(t2) {
		t.Fatalf("first/last seen wrong: %v..%v", aws.FirstSeen, aws.LastSeen)
	}
	if !(got[0].Score > got[1].Score) {
		t.Fatalf("expected descending score order: %v vs %v", got[0].Score, got[1].Score)
	}
}

func TestCorrelateMergesAcrossSources(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	cands := []model.Candidate{
		{SecretType: "AWS", Raw: "AKIA1", Verified: false, Repo: repo, SHA: "h",
			Occurrence: model.Occurrence{Repo: repo, SHA: "h", Source: "history"}},
		{SecretType: "AWS", Raw: "AKIA1", Verified: true, Repo: repo, SHA: "d",
			Occurrence: model.Occurrence{Repo: repo, SHA: "d", Source: "deleted"}},
	}
	got := Correlate(context.Background(), cands, DefaultWeights())
	if len(got) != 1 {
		t.Fatalf("want 1 merged finding, got %d", len(got))
	}
	if len(got[0].Occurrences) != 2 {
		t.Fatalf("want 2 occurrences, got %d", len(got[0].Occurrences))
	}
	if !got[0].Verified {
		t.Fatal("verified should be OR across sources")
	}
}

func TestCorrelateCarriesCapabilities(t *testing.T) {
	repo := model.RepoRef{Owner: "a", Name: "b"}
	cands := []model.Candidate{
		{SecretType: "Github", Raw: "t", Verified: true, Capabilities: "user:bob; scopes: repo",
			Occurrence: model.Occurrence{Repo: repo, SHA: "s"}},
	}
	got := Correlate(context.Background(), cands, DefaultWeights())
	if len(got) != 1 || got[0].Capabilities != "user:bob; scopes: repo" {
		t.Fatalf("capabilities not carried: %+v", got)
	}
}
