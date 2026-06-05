package discover

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/smakarim/revenant/internal/model"
)

// Getter is the subset of githubclient.Client the Events backend needs.
type Getter interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

// EventsAPI discovers candidate dangling commits from a repo's recent public
// events. Each PushEvent payload carries a `before` SHA — the prior ref tip. For a
// force-push or branch delete that commit is no longer reachable from any branch
// but is still fetchable by SHA, which is exactly where deleted secrets hide.
//
// The GitHub Events API returns roughly the last 90 days, up to ~300 events per
// repo (so this is a recent-window source; deeper history needs a GH Archive /
// BigQuery backfill, which is out of scope for the keyless default).
type EventsAPI struct {
	Get      Getter
	MaxPages int // default 3 (~300 events at 100/page)
}

// Discover pages the repo's events and returns the `before` SHA of every
// PushEvent (deduped, zero-SHA dropped). WasForcePush flags the zero-distinct-size
// case (a branch delete / history rewrite with no new reachable commits).
func (e *EventsAPI) Discover(ctx context.Context, repo model.RepoRef) ([]model.HiddenCommit, error) {
	pages := e.MaxPages
	if pages <= 0 {
		pages = 3
	}
	seen := map[string]bool{}
	var out []model.HiddenCommit
	for page := 1; page <= pages; page++ {
		url := fmt.Sprintf("https://api.github.com/repos/%s/%s/events?per_page=100&page=%d", repo.Owner, repo.Name, page)
		body, err := e.Get.Get(ctx, url)
		if err != nil {
			return out, err
		}
		var items []pushEvent
		if err := json.Unmarshal(body, &items); err != nil {
			return out, err
		}
		if len(items) == 0 {
			break
		}
		for _, it := range items {
			if it.Type != "PushEvent" || it.Payload.Before == "" {
				continue
			}
			if isZeroSHA(it.Payload.Before) || seen[it.Payload.Before] {
				continue
			}
			seen[it.Payload.Before] = true
			out = append(out, model.HiddenCommit{
				Repo:         repo,
				SHA:          it.Payload.Before,
				Source:       "events",
				WasForcePush: it.Payload.DistinctSize == 0,
			})
		}
	}
	return out, nil
}

// isZeroSHA reports whether s is the all-zero SHA (the `before` of an initial
// push to a new branch), which is not a real commit.
func isZeroSHA(s string) bool {
	for _, c := range s {
		if c != '0' {
			return false
		}
	}
	return len(s) > 0
}
