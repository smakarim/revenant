package discover

import (
	"context"

	"github.com/smakarim/revenant/internal/githubclient"
	"github.com/smakarim/revenant/internal/model"
)

func commitProbeURL(repo model.RepoRef, prefix string) string {
	return "https://github.com/" + repo.Owner + "/" + repo.Name + "/commit/" + prefix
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
