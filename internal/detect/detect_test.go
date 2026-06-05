package detect

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

type fakeScanner struct {
	lines      [][]byte
	gotDir     string
	sawFiles   int
	sawContent string
}

func (f *fakeScanner) Scan(_ context.Context, dir string, _ bool) ([][]byte, error) {
	f.gotDir = dir
	entries, _ := os.ReadDir(dir)
	f.sawFiles = len(entries)
	if len(entries) > 0 {
		b, _ := os.ReadFile(filepath.Join(dir, entries[0].Name()))
		f.sawContent = string(b)
	}
	return f.lines, nil
}

func TestDetectStagesPatchAndParses(t *testing.T) {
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
	fs := &fakeScanner{lines: lines}
	d := New(fs)
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	occ := model.Occurrence{Repo: repo, SHA: "deadbeef", AuthorName: "Jane"}
	got, err := d.Detect(context.Background(), repo, "deadbeef", []byte("patch-body"), occ)
	if err != nil {
		t.Fatal(err)
	}
	// Regression: the patch must be staged into a real temp dir, NOT scanned as the SHA.
	if fs.gotDir == "deadbeef" || fs.gotDir == "" {
		t.Fatalf("scanner got dir %q; expected a temp dir", fs.gotDir)
	}
	if fs.sawFiles != 1 || fs.sawContent != "patch-body" {
		t.Fatalf("patch not staged: files=%d content=%q", fs.sawFiles, fs.sawContent)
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
