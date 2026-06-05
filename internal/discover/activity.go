package discover

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/smakarim/revenant/internal/model"
)

// ActivityAPI discovers dangling commits from a repo's activity log
// (GET /repos/{owner}/{repo}/activity). Unlike the events firehose this is
// immediate and precise: "force_push" and "branch_deletion" entries carry the
// overwritten `before` SHA — exactly the now-unreachable commit where deleted
// secrets live. Requires a token (the activity endpoint needs repo read access);
// EventsAPI is the keyless fallback.
type ActivityAPI struct {
	Get      Getter
	MaxPages int // default 3
}

type activityEntry struct {
	ActivityType string `json:"activity_type"`
	Ref          string `json:"ref"`
	Before       string `json:"before"`
	After        string `json:"after"`
}

// Discover pages the activity log and returns the `before` SHA of every
// force-push / branch-deletion (deduped, zero-SHA dropped).
func (a *ActivityAPI) Discover(ctx context.Context, repo model.RepoRef) ([]model.HiddenCommit, error) {
	pages := a.MaxPages
	if pages <= 0 {
		pages = 3
	}
	seen := map[string]bool{}
	var out []model.HiddenCommit
	for page := 1; page <= pages; page++ {
		url := fmt.Sprintf("https://api.github.com/repos/%s/%s/activity?per_page=100&page=%d", repo.Owner, repo.Name, page)
		body, err := a.Get.Get(ctx, url)
		if err != nil {
			return out, err
		}
		var items []activityEntry
		if err := json.Unmarshal(body, &items); err != nil {
			return out, err
		}
		if len(items) == 0 {
			break
		}
		for _, it := range items {
			if it.ActivityType != "force_push" && it.ActivityType != "branch_deletion" {
				continue
			}
			if it.Before == "" || isZeroSHA(it.Before) || seen[it.Before] {
				continue
			}
			seen[it.Before] = true
			out = append(out, model.HiddenCommit{
				Repo:         repo,
				SHA:          it.Before,
				Source:       "activity",
				WasForcePush: true,
			})
		}
	}
	return out, nil
}
