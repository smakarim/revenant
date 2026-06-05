package discover

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/abdulkarim/revenant/internal/githubclient"
	"github.com/abdulkarim/revenant/internal/model"
)

func commitProbeURL(repo model.RepoRef, prefix string) string {
	return "https://github.com/" + repo.Owner + "/" + repo.Name + "/commit/" + prefix
}

func clickHouseURL(base, sql string) string {
	return base + "/?query=" + url.QueryEscape(sql)
}

// NewProbe builds a ProbeFunc backed by the shared client: existence == non-404.
func NewProbe(c *githubclient.Client) ProbeFunc {
	return func(ctx context.Context, repo model.RepoRef, prefix string) (bool, error) {
		_, err := c.Get(ctx, commitProbeURL(repo, prefix))
		if err == githubclient.ErrNotFound {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return true, nil
	}
}

// NewCHQuery builds a CHQueryFunc that GETs the public ClickHouse HTTP endpoint.
func NewCHQuery(c *githubclient.Client, base string) CHQueryFunc {
	return func(ctx context.Context, sql string) ([]CHRow, error) {
		body, err := c.Get(ctx, clickHouseURL(base, sql))
		if err != nil {
			return nil, err
		}
		var rows []CHRow
		for _, line := range splitNonEmpty(body) {
			var raw struct {
				SHA string `json:"sha"`
			}
			if err := json.Unmarshal(line, &raw); err != nil {
				continue
			}
			rows = append(rows, CHRow{SHA: raw.SHA, ForcePush: true})
		}
		return rows, nil
	}
}

func splitNonEmpty(b []byte) [][]byte {
	var out [][]byte
	start := 0
	for i, c := range b {
		if c == '\n' {
			if i > start {
				out = append(out, b[start:i])
			}
			start = i + 1
		}
	}
	if start < len(b) {
		out = append(out, b[start:])
	}
	return out
}
