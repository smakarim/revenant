package discover

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/abdulkarim/revenant/internal/model"
)

// LineSource returns the raw text of relevant GH Archive hour files for a repo.
// In production this downloads + gunzips data.gharchive.org hourly files; in tests
// it is injected. Each returned string is a blob of newline-delimited JSON events.
type LineSource func(ctx context.Context, repo model.RepoRef) ([]string, error)

// ArchiveFiles discovers force-push "before" SHAs from GH Archive hourly files.
type ArchiveFiles struct {
	Source LineSource
}

type pushEvent struct {
	Type string `json:"type"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	Payload struct {
		Before       string `json:"before"`
		DistinctSize int    `json:"distinct_size"`
		Size         int    `json:"size"`
	} `json:"payload"`
}

// Discover scans the archive blobs and returns force-push before-SHAs for repo.
// Heuristic: a PushEvent with distinct_size==0 (no new reachable commits) but a
// non-empty before is a force-push/branch-delete whose `before` commit is now dangling.
func (a *ArchiveFiles) Discover(ctx context.Context, repo model.RepoRef) ([]model.HiddenCommit, error) {
	blobs, err := a.Source(ctx, repo)
	if err != nil {
		return nil, err
	}
	want := repo.String()
	var out []model.HiddenCommit
	for _, blob := range blobs {
		for _, line := range strings.Split(blob, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			var ev pushEvent
			if err := json.Unmarshal([]byte(line), &ev); err != nil {
				continue
			}
			if ev.Type != "PushEvent" || ev.Repo.Name != want {
				continue
			}
			if ev.Payload.Before == "" || ev.Payload.DistinctSize != 0 {
				continue
			}
			out = append(out, model.HiddenCommit{
				Repo:         repo,
				SHA:          ev.Payload.Before,
				Source:       "archive-files",
				WasForcePush: true,
			})
		}
	}
	return out, nil
}
