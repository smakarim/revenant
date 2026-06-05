package scan

import (
	"context"
	"os"
	"testing"

	"github.com/smakarim/revenant/internal/model"
)

type fakeGit struct{ lines [][]byte }

func (f fakeGit) ScanGit(_ context.Context, _ string) ([][]byte, error) { return f.lines, nil }

func splitLines(b []byte) [][]byte {
	var out [][]byte
	start := 0
	for i, c := range b {
		if c == '\n' {
			if i > start {
				out = append(out, b[start:i])
			}
			start = i + 1
		}
	}
	if start < len(b) {
		out = append(out, b[start:])
	}
	return out
}

func TestHistoryScannerMapsTruffleHogGit(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/trufflehog_git.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	h := &HistoryScanner{Git: fakeGit{lines: splitLines(raw)}}
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	got, err := h.Scan(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 candidates, got %d", len(got))
	}
	c0 := got[0]
	if c0.SecretType != "AWS" || c0.Raw != "AKIAEXAMPLE1" || !c0.Verified {
		t.Fatalf("c0 = %+v", c0)
	}
	if c0.SHA != "abc123" || c0.Occurrence.SHA != "abc123" {
		t.Fatalf("c0 sha = %+v", c0.Occurrence)
	}
	if c0.Occurrence.Source != "history" {
		t.Fatalf("source = %q", c0.Occurrence.Source)
	}
	if c0.Occurrence.AuthorName != "Jane Dev" || c0.Occurrence.AuthorEmail != "jane@acme.io" {
		t.Fatalf("author = %+v", c0.Occurrence)
	}
	if c0.Occurrence.CommittedAt.IsZero() {
		t.Fatal("expected parsed timestamp")
	}
	if got[1].Occurrence.AuthorEmail != "bob@acme.io" {
		t.Fatalf("c1 email = %q", got[1].Occurrence.AuthorEmail)
	}
}

func TestCloneURLAuth(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	if got := cloneURL(repo, ""); got != "https://github.com/acme/web.git" {
		t.Fatalf("keyless = %q", got)
	}
	if got := cloneURL(repo, "ghp_x"); got != "https://x-access-token:ghp_x@github.com/acme/web.git" {
		t.Fatalf("authed = %q", got)
	}
}
