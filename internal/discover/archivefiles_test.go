package discover

import (
	"context"
	"strings"
	"testing"

	"github.com/abdulkarim/revenant/internal/model"
)

func TestArchiveFilesExtractsForcePushBefore(t *testing.T) {
	events := strings.Join([]string{
		`{"type":"PushEvent","repo":{"name":"acme/web"},"payload":{"before":"deadbeef","size":0,"distinct_size":0}}`,
		`{"type":"PushEvent","repo":{"name":"acme/web"},"payload":{"before":"cafef00d","size":3,"distinct_size":3}}`,
		`{"type":"PushEvent","repo":{"name":"other/repo"},"payload":{"before":"99999999","size":0,"distinct_size":0}}`,
		`{"type":"WatchEvent","repo":{"name":"acme/web"}}`,
	}, "\n")

	af := &ArchiveFiles{Source: func(_ context.Context, _ model.RepoRef) ([]string, error) {
		return []string{events}, nil
	}}
	got, err := af.Discover(context.Background(), model.RepoRef{Owner: "acme", Name: "web"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 force-push before-sha, got %d: %+v", len(got), got)
	}
	if got[0].SHA != "deadbeef" || !got[0].WasForcePush || got[0].Source != "archive-files" {
		t.Fatalf("unexpected commit: %+v", got[0])
	}
}
