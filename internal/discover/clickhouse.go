package discover

import (
	"context"

	"github.com/abdulkarim/revenant/internal/model"
)

// CHRow is one row from the ClickHouse github_events query.
type CHRow struct {
	SHA       string
	ForcePush bool
}

// CHQueryFunc runs a ClickHouse SQL query and returns rows. Injected for tests;
// in production it GETs the public HTTP endpoint with FORMAT JSONEachRow.
type CHQueryFunc func(ctx context.Context, sql string) ([]CHRow, error)

// ClickHouse discovers force-push SHAs from the public github_events dataset.
type ClickHouse struct {
	Query CHQueryFunc
}

func (c *ClickHouse) sql(repo model.RepoRef) string {
	return "SELECT sha, 1 AS force_push FROM github_events " +
		"WHERE event_type='PushEvent' AND repo_name='" + repo.String() + "' " +
		"AND distinct_size=0 AND sha != '' FORMAT JSONEachRow"
}

// Discover runs the query and maps rows to HiddenCommits, dropping empty SHAs.
func (c *ClickHouse) Discover(ctx context.Context, repo model.RepoRef) ([]model.HiddenCommit, error) {
	rows, err := c.Query(ctx, c.sql(repo))
	if err != nil {
		return nil, err
	}
	var out []model.HiddenCommit
	for _, r := range rows {
		if r.SHA == "" {
			continue
		}
		out = append(out, model.HiddenCommit{
			Repo:         repo,
			SHA:          r.SHA,
			Source:       "clickhouse",
			WasForcePush: r.ForcePush,
		})
	}
	return out, nil
}
