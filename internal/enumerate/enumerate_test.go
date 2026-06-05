package enumerate

import (
	"context"
	"testing"

	"github.com/smakarim/revenant/internal/target"
)

type fakeGetter struct{ pages map[string][]byte }

func (f fakeGetter) Get(_ context.Context, url string) ([]byte, error) {
	if b, ok := f.pages[url]; ok {
		return b, nil
	}
	return []byte("[]"), nil // unmapped pages are empty (terminates pagination)
}

func hasRepo(repos []string, want string) bool {
	for _, r := range repos {
		if r == want {
			return true
		}
	}
	return false
}

func TestEnumerateUserGists(t *testing.T) {
	g := fakeGetter{pages: map[string][]byte{
		"https://api.github.com/users/bob/repos?per_page=100&page=1": []byte(`[{"full_name":"bob/r1"}]`),
		"https://api.github.com/users/bob/gists?per_page=100&page=1": []byte(`[{"id":"g1","owner":{"login":"bob"}}]`),
	}}
	repos, gists, err := Enumerate(context.Background(), g, target.Spec{User: "bob"}, Options{Gists: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 1 || repos[0].String() != "bob/r1" {
		t.Fatalf("repos = %+v", repos)
	}
	if len(gists) != 1 || gists[0].ID != "g1" || gists[0].Owner != "bob" {
		t.Fatalf("gists = %+v", gists)
	}
}

func TestEnumerateOrgMembers(t *testing.T) {
	g := fakeGetter{pages: map[string][]byte{
		"https://api.github.com/orgs/acme/repos?per_page=100&page=1":   []byte(`[{"full_name":"acme/o1"}]`),
		"https://api.github.com/orgs/acme/members?per_page=100&page=1": []byte(`[{"login":"alice"}]`),
		"https://api.github.com/users/alice/repos?per_page=100&page=1": []byte(`[{"full_name":"alice/a1"}]`),
		"https://api.github.com/users/alice/gists?per_page=100&page=1": []byte(`[{"id":"ag","owner":{"login":"alice"}}]`),
	}}
	repos, gists, err := Enumerate(context.Background(), g, target.Spec{Org: "acme"}, Options{Members: true, Gists: true})
	if err != nil {
		t.Fatal(err)
	}
	var rs []string
	for _, r := range repos {
		rs = append(rs, r.String())
	}
	if !hasRepo(rs, "acme/o1") || !hasRepo(rs, "alice/a1") {
		t.Fatalf("repos = %+v", rs)
	}
	if len(gists) != 1 || gists[0].ID != "ag" {
		t.Fatalf("gists = %+v", gists)
	}
}

func TestEnumerateOrgAloneNoGists(t *testing.T) {
	g := fakeGetter{pages: map[string][]byte{
		"https://api.github.com/orgs/acme/repos?per_page=100&page=1": []byte(`[{"full_name":"acme/o1"}]`),
	}}
	repos, gists, err := Enumerate(context.Background(), g, target.Spec{Org: "acme"}, Options{Members: false, Gists: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 1 || len(gists) != 0 {
		t.Fatalf("repos=%+v gists=%+v", repos, gists)
	}
}
