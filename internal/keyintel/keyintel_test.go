package keyintel

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/smakarim/revenant/internal/model"
)

func TestGitHubAnalyzerParsesScopes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "token ghp_x" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("X-OAuth-Scopes", "repo, workflow")
		io.WriteString(w, `{"login":"bob"}`)
	}))
	defer srv.Close()
	a := &GitHubAnalyzer{BaseURL: srv.URL}
	got, err := a.Analyze(context.Background(), "ghp_x")
	if err != nil {
		t.Fatal(err)
	}
	if got != "user:bob; scopes: repo, workflow" {
		t.Fatalf("got %q", got)
	}
}

func TestGitHubAnalyzerEmptyScopes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"login":"fg"}`)
	}))
	defer srv.Close()
	a := &GitHubAnalyzer{BaseURL: srv.URL}
	got, _ := a.Analyze(context.Background(), "x")
	if got != "user:fg; scopes: (none / fine-grained)" {
		t.Fatalf("got %q", got)
	}
}

func TestGitHubAnalyzerNon200Errors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	a := &GitHubAnalyzer{BaseURL: srv.URL}
	if _, err := a.Analyze(context.Background(), "bad"); err == nil {
		t.Fatal("expected error on non-200")
	}
}

type fakeAnalyzer struct{ calls int }

func (f *fakeAnalyzer) Analyze(_ context.Context, raw string) (string, error) {
	f.calls++
	return "caps:" + raw, nil
}

func TestEnrichVerifiedTargetsOnlyAndDedups(t *testing.T) {
	fa := &fakeAnalyzer{}
	cands := []model.Candidate{
		{SecretType: "Github", Raw: "t1", Verified: true},
		{SecretType: "Github", Raw: "t1", Verified: true},
		{SecretType: "Github", Raw: "t2", Verified: false},
		{SecretType: "AWS", Raw: "a1", Verified: true},
	}
	out := Enrich(context.Background(), cands, map[string]Analyzer{"Github": fa})
	if fa.calls != 1 {
		t.Fatalf("analyze calls = %d, want 1 (dedup)", fa.calls)
	}
	if out[0].Capabilities != "caps:t1" || out[1].Capabilities != "caps:t1" {
		t.Fatalf("verified github not enriched: %+v", out[:2])
	}
	if out[2].Capabilities != "" || out[3].Capabilities != "" {
		t.Fatalf("non-target enriched: %+v", out[2:])
	}
}
