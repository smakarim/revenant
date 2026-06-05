package target

import (
	"context"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

type fakeGetter struct{ pages map[string][]byte }

func (f fakeGetter) Get(_ context.Context, url string) ([]byte, error) {
	return f.pages[url], nil
}

func TestResolveExplicitRepos(t *testing.T) {
	got, err := Resolve(context.Background(), nil, Spec{Repos: []string{"acme/web", "acme/api"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].String() != "acme/web" || got[1].String() != "acme/api" {
		t.Fatalf("got %+v", got)
	}
}

func TestResolveOrgPaginates(t *testing.T) {
	g := fakeGetter{pages: map[string][]byte{
		"https://api.github.com/orgs/acme/repos?per_page=100&page=1": []byte(`[{"full_name":"acme/web"},{"full_name":"acme/api"}]`),
		"https://api.github.com/orgs/acme/repos?per_page=100&page=2": []byte(`[]`),
	}}
	got, err := Resolve(context.Background(), g, Spec{Org: "acme"})
	if err != nil {
		t.Fatal(err)
	}
	want := []model.RepoRef{{Owner: "acme", Name: "web"}, {Owner: "acme", Name: "api"}}
	if len(got) != len(want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
}
