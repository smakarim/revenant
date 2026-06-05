package fetch

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/smakarim/revenant/internal/model"
)

type fakeGetter struct{ body []byte }

func (f fakeGetter) Get(_ context.Context, _ string) ([]byte, error) { return f.body, nil }

func TestFetchParsesAuthorAndDiff(t *testing.T) {
	commit := `{
	  "sha":"deadbeef",
	  "commit":{"author":{"name":"Jane Dev","email":"jane@acme.io","date":"2025-04-01T10:00:00Z"}},
	  "files":[{"filename":"creds.env","patch":"@@ -0,0 +1 @@\n+AWS_SECRET=AKIAEXAMPLE"}]
	}`
	f := New(fakeGetter{body: []byte(commit)})
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	res, err := f.Fetch(context.Background(), repo, "deadbeef")
	if err != nil {
		t.Fatal(err)
	}
	if res.Occurrence.AuthorName != "Jane Dev" || res.Occurrence.AuthorEmail != "jane@acme.io" {
		t.Fatalf("author parse: %+v", res.Occurrence)
	}
	if res.Occurrence.CommittedAt.IsZero() {
		t.Fatal("expected parsed commit date")
	}
	if !strings.Contains(string(res.Patch), "AKIAEXAMPLE") {
		t.Fatalf("expected diff to contain the secret, got: %q", string(res.Patch))
	}
	if !strings.Contains(string(res.Patch), "creds.env") {
		t.Fatalf("expected diff to include filename, got: %q", string(res.Patch))
	}
}

func TestFetchFileDecodesBase64(t *testing.T) {
	enc := base64.StdEncoding.EncodeToString([]byte("AWS_SECRET=AKIAEXAMPLE"))
	js := `{"content":"` + enc + `","encoding":"base64"}`
	f := New(fakeGetter{body: []byte(js)})
	got, err := f.FetchFile(context.Background(), model.RepoRef{Owner: "a", Name: "b"}, "dir/x.env")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "AWS_SECRET=AKIAEXAMPLE" {
		t.Fatalf("got %q", string(got))
	}
}
