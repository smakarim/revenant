package fetch

import (
	"context"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

type fakeGetter struct{ body []byte }

func (f fakeGetter) Get(_ context.Context, _ string) ([]byte, error) { return f.body, nil }

func TestFetchParsesAuthorAndPatch(t *testing.T) {
	patch := "From abc Mon Sep 17 00:00:00 2001\n" +
		"From: Jane Dev <jane@acme.io>\n" +
		"Date: Tue, 1 Apr 2025 10:00:00 +0000\n" +
		"Subject: [PATCH] add config\n\n" +
		"diff --git a/cfg b/cfg\n+AWS_SECRET=AKIAEXAMPLE\n"
	f := New(fakeGetter{body: []byte(patch)})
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
	if len(res.Patch) == 0 {
		t.Fatal("expected patch bytes")
	}
}
