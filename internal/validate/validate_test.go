package validate

import (
	"context"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

func TestVerifiesEachUniqueSecretOnce(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	cands := []model.Candidate{
		{SecretType: "AWS", Raw: "AKIA1", Repo: repo, SHA: "a"},
		{SecretType: "AWS", Raw: "AKIA1", Repo: repo, SHA: "b"},
		{SecretType: "Stripe", Raw: "sk_2", Repo: repo, SHA: "c"},
	}
	var calls int
	verifier := func(_ context.Context, _ model.Candidate) (bool, error) {
		calls++
		return true, nil
	}
	got, err := Verify(context.Background(), cands, verifier)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("expected 2 verification calls (unique secrets), got %d", calls)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 candidates back, got %d", len(got))
	}
	for _, c := range got {
		if !c.Verified {
			t.Fatalf("candidate not marked verified: %+v", c)
		}
	}
}
