package discover

import (
	"context"
	"testing"

	"github.com/smakarim/revenant/internal/model"
)

func TestActivityAPIExtractsForcePushAndDeletion(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	page1 := `[
	  {"activity_type":"force_push","ref":"refs/heads/main","before":"03e0f0f5","after":"66c61818"},
	  {"activity_type":"branch_deletion","ref":"refs/heads/tmp","before":"d00dfeed","after":"0000000000000000000000000000000000000000"},
	  {"activity_type":"push","ref":"refs/heads/main","before":"beef5678","after":"abcd1234"},
	  {"activity_type":"branch_creation","ref":"refs/heads/main","before":"0000000000000000000000000000000000000000","after":"03e0f0f5"}
	]`
	g := fakeEventsGetter{pages: map[string][]byte{
		"https://api.github.com/repos/acme/web/activity?per_page=100&page=1": []byte(page1),
		"https://api.github.com/repos/acme/web/activity?per_page=100&page=2": []byte(`[]`),
		"https://api.github.com/repos/acme/web/activity?per_page=100&page=3": []byte(`[]`),
	}}
	a := &ActivityAPI{Get: g}
	got, err := a.Discover(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	// Only the force_push and branch_deletion before-SHAs (not the plain push,
	// not the zero-SHA branch_creation).
	if len(got) != 2 {
		t.Fatalf("want 2 dangling SHAs, got %d: %+v", len(got), got)
	}
	if got[0].SHA != "03e0f0f5" || got[0].Source != "activity" || !got[0].WasForcePush {
		t.Fatalf("got[0]=%+v", got[0])
	}
	if got[1].SHA != "d00dfeed" {
		t.Fatalf("got[1]=%+v", got[1])
	}
}
