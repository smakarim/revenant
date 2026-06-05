package discover

import (
	"context"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

type fakeDisc struct {
	out []model.HiddenCommit
	err error
}

func (f fakeDisc) Discover(_ context.Context, _ model.RepoRef) ([]model.HiddenCommit, error) {
	return f.out, f.err
}

func TestRunnerMergesAndDedups(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	a := fakeDisc{out: []model.HiddenCommit{{Repo: repo, SHA: "aaaa", Source: "clickhouse"}}}
	b := fakeDisc{out: []model.HiddenCommit{
		{Repo: repo, SHA: "aaaa", Source: "bruteforce"},
		{Repo: repo, SHA: "bbbb", Source: "bruteforce"},
	}}
	r := NewRunner(a, b)
	got, err := r.Run(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 unique commits, got %d: %+v", len(got), got)
	}
}

func TestRunnerSkipsBackendErrors(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	good := fakeDisc{out: []model.HiddenCommit{{Repo: repo, SHA: "cccc"}}}
	bad := fakeDisc{err: context.DeadlineExceeded}
	r := NewRunner(bad, good)
	got, err := r.Run(context.Background(), repo)
	if err != nil {
		t.Fatalf("runner must not fail when one backend errors: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1, got %d", len(got))
	}
}
