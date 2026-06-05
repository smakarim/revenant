package detect

import (
	"context"
	"os"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

type fakeScanner struct{ lines [][]byte }

func (f fakeScanner) Scan(_ context.Context, _ string, _ bool) ([][]byte, error) {
	return f.lines, nil
}

func TestDetectParsesTruffleHogJSON(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/trufflehog_output.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	var lines [][]byte
	for _, l := range splitLines(raw) {
		if len(l) > 0 {
			lines = append(lines, l)
		}
	}
	d := New(fakeScanner{lines: lines})
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	occ := model.Occurrence{Repo: repo, SHA: "deadbeef", AuthorName: "Jane"}
	got, err := d.Detect(context.Background(), repo, "deadbeef", []byte("patch"), occ)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 candidates, got %d", len(got))
	}
	if got[0].SecretType != "AWS" || got[0].Raw != "AKIAEXAMPLE" {
		t.Fatalf("candidate0 = %+v", got[0])
	}
	if got[0].Occurrence.AuthorName != "Jane" {
		t.Fatalf("occurrence not threaded: %+v", got[0].Occurrence)
	}
}

func splitLines(b []byte) [][]byte {
	var out [][]byte
	start := 0
	for i, c := range b {
		if c == '\n' {
			out = append(out, b[start:i])
			start = i + 1
		}
	}
	if start < len(b) {
		out = append(out, b[start:])
	}
	return out
}
