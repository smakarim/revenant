package discover

import (
	"context"
	"testing"

	"github.com/smakarim/revenant/internal/model"
)

type fakeEventsGetter struct {
	pages map[string][]byte
}

func (f fakeEventsGetter) Get(_ context.Context, url string) ([]byte, error) {
	return f.pages[url], nil
}

func TestEventsAPIExtractsBeforeSHAs(t *testing.T) {
	repo := model.RepoRef{Owner: "acme", Name: "web"}
	page1 := `[
	  {"type":"PushEvent","repo":{"name":"acme/web"},"payload":{"before":"cafe1234","distinct_size":0}},
	  {"type":"PushEvent","repo":{"name":"acme/web"},"payload":{"before":"cafe1234","distinct_size":0}},
	  {"type":"PushEvent","repo":{"name":"acme/web"},"payload":{"before":"beef5678","distinct_size":2}},
	  {"type":"PushEvent","repo":{"name":"acme/web"},"payload":{"before":"0000000000000000000000000000000000000000","distinct_size":1}},
	  {"type":"WatchEvent","repo":{"name":"acme/web"},"payload":{}}
	]`
	g := fakeEventsGetter{pages: map[string][]byte{
		"https://api.github.com/repos/acme/web/events?per_page=100&page=1": []byte(page1),
		"https://api.github.com/repos/acme/web/events?per_page=100&page=2": []byte(`[]`),
		"https://api.github.com/repos/acme/web/events?per_page=100&page=3": []byte(`[]`),
	}}
	e := &EventsAPI{Get: g}
	got, err := e.Discover(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 unique non-zero before-SHAs, got %d: %+v", len(got), got)
	}
	if got[0].SHA != "cafe1234" || got[0].Source != "events" || !got[0].WasForcePush {
		t.Fatalf("got[0]=%+v", got[0])
	}
	// distinct_size>0 => not flagged as the zero-distinct force-push case.
	if got[1].SHA != "beef5678" || got[1].WasForcePush {
		t.Fatalf("got[1]=%+v", got[1])
	}
}
