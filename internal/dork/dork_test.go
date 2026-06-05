package dork

import (
	"context"
	"strings"
	"testing"

	"github.com/smakarim/revenant/internal/model"
)

type fakeGetter struct{ body []byte }

func (f fakeGetter) Get(_ context.Context, _ string) ([]byte, error) { return f.body, nil }

type fakeSearcher struct{ hits []Hit }

func (f fakeSearcher) SearchCode(_ context.Context, _ string) ([]Hit, error) { return f.hits, nil }

func TestExpand(t *testing.T) {
	got := Expand([]string{`"{term}" {domain}`}, "acme", "acme.com")
	if got[0] != `"acme" acme.com` {
		t.Fatalf("got %q", got[0])
	}
}

func TestCorpusSubstitutesAndGatesDomain(t *testing.T) {
	noDomain := Corpus("acme", "")
	for _, q := range noDomain {
		if strings.Contains(q, "{term}") || strings.Contains(q, "{domain}") {
			t.Fatalf("unsubstituted placeholder: %q", q)
		}
		if strings.Contains(q, "acme.com") {
			t.Fatalf("domain dork present when domain empty: %q", q)
		}
	}
	found := false
	for _, q := range noDomain {
		if q == `"acme" filename:.env` {
			found = true
		}
	}
	if !found {
		t.Fatal(`expected "acme" filename:.env in corpus`)
	}
	withDomain := Corpus("acme", "acme.com")
	hasDomain := false
	for _, q := range withDomain {
		if strings.Contains(q, "acme.com") {
			hasDomain = true
		}
	}
	if !hasDomain {
		t.Fatal("expected a domain dork when domain set")
	}
}

func TestSearchCodeParses(t *testing.T) {
	js := `{"items":[{"path":"config/.env","repository":{"full_name":"acme/web"}},{"path":"x","repository":{"full_name":"not-a-repo"}}]}`
	s := &APISearcher{Get: fakeGetter{body: []byte(js)}}
	hits, err := s.SearchCode(context.Background(), "q")
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 {
		t.Fatalf("want 1 hit (malformed skipped), got %d", len(hits))
	}
	if hits[0].Repo.String() != "acme/web" || hits[0].Path != "config/.env" {
		t.Fatalf("hit = %+v", hits[0])
	}
}

func TestHuntDedupsAndCaps(t *testing.T) {
	ab := model.RepoRef{Owner: "a", Name: "b"}
	h := []Hit{{Repo: ab, Path: "p1"}, {Repo: ab, Path: "p2"}}
	s := fakeSearcher{hits: h}
	got, trunc := Hunt(context.Background(), s, []string{"q1", "q2"}, 0)
	if len(got) != 2 || trunc {
		t.Fatalf("dedup: got %d trunc=%v", len(got), trunc)
	}
	got, trunc = Hunt(context.Background(), s, []string{"q1", "q2"}, 1)
	if len(got) != 1 || !trunc {
		t.Fatalf("cap: got %d trunc=%v", len(got), trunc)
	}
}
