package discover

import (
	"context"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

func TestBruteforceCollectsHits(t *testing.T) {
	bf := &Bruteforce{
		PrefixLen: 4,
		Probe: func(_ context.Context, _ model.RepoRef, prefix string) (bool, error) {
			return prefix == "0a1b", nil
		},
		Limit: 0,
	}
	got, err := bf.Discover(context.Background(), model.RepoRef{Owner: "acme", Name: "web"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].SHA != "0a1b" || got[0].Source != "bruteforce" {
		t.Fatalf("got %+v", got)
	}
}

func TestBruteforceRespectsLimit(t *testing.T) {
	var probes int
	bf := &Bruteforce{
		PrefixLen: 4,
		Probe: func(_ context.Context, _ model.RepoRef, _ string) (bool, error) {
			probes++
			return false, nil
		},
		Limit: 10,
	}
	if _, err := bf.Discover(context.Background(), model.RepoRef{Owner: "a", Name: "b"}); err != nil {
		t.Fatal(err)
	}
	if probes != 10 {
		t.Fatalf("expected probe cap of 10, got %d", probes)
	}
}
