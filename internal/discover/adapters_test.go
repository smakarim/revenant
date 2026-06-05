package discover

import (
	"testing"

	"github.com/smakarim/revenant/internal/model"
)

func TestCommitProbeURL(t *testing.T) {
	got := commitProbeURL(model.RepoRef{Owner: "acme", Name: "web"}, "0a1b")
	want := "https://github.com/acme/web/commit/0a1b"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}
