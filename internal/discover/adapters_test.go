package discover

import (
	"strings"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

func TestCommitProbeURL(t *testing.T) {
	got := commitProbeURL(model.RepoRef{Owner: "acme", Name: "web"}, "0a1b")
	want := "https://github.com/acme/web/commit/0a1b"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestClickHouseHTTPURL(t *testing.T) {
	got := clickHouseURL("https://play.clickhouse.com", "SELECT 1")
	if !strings.Contains(got, "query=SELECT+1") {
		t.Fatalf("unexpected url: %q", got)
	}
}
