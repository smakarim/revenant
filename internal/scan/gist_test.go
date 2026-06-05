package scan

import (
	"context"
	"testing"

	"github.com/smakarim/revenant/internal/model"
)

func TestGistScannerScansAndTags(t *testing.T) {
	line := []byte(`{"DetectorName":"AWS","Raw":"AKIA9","Verified":false,"SourceMetadata":{"Data":{"Git":{"commit":"g0","file":"x","email":"e@x.io","timestamp":"2024-01-01 00:00:00 +0000"}}}}`)
	s := &GistScanner{Git: fakeGit{lines: [][]byte{line}}}
	got, err := s.ScanGist(context.Background(), model.GistRef{Owner: "bob", ID: "abc123"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 candidate, got %d", len(got))
	}
	c := got[0]
	if c.Occurrence.Source != "gist" {
		t.Fatalf("source = %q", c.Occurrence.Source)
	}
	if c.Occurrence.Repo.Owner != "bob" || c.Occurrence.Repo.Name != "gist/abc123" {
		t.Fatalf("repo = %+v", c.Occurrence.Repo)
	}
	if c.SHA != "g0" || c.SecretType != "AWS" {
		t.Fatalf("candidate = %+v", c)
	}
}

func TestGistCloneURL(t *testing.T) {
	if got := gistCloneURL("abc", ""); got != "https://gist.github.com/abc.git" {
		t.Fatalf("keyless = %q", got)
	}
	if got := gistCloneURL("abc", "ghp_x"); got != "https://x-access-token:ghp_x@gist.github.com/abc.git" {
		t.Fatalf("authed = %q", got)
	}
}
