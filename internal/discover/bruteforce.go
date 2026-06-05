package discover

import (
	"context"
	"fmt"

	"github.com/abdulkarim/revenant/internal/model"
)

// ProbeFunc reports whether a commit with the given hex prefix exists in repo.
type ProbeFunc func(ctx context.Context, repo model.RepoRef, prefix string) (bool, error)

// Bruteforce is the CFOR backend: enumerate short hex SHA prefixes and keep hits.
type Bruteforce struct {
	PrefixLen int       // hex chars to brute-force (default 4)
	Probe     ProbeFunc // existence check (wraps githubclient in production)
	Limit     int       // max probes (0 = full space); guards rate budget
}

const hexDigits = "0123456789abcdef"

// Discover enumerates prefixes and returns commits for those that exist.
func (b *Bruteforce) Discover(ctx context.Context, repo model.RepoRef) ([]model.HiddenCommit, error) {
	n := b.PrefixLen
	if n <= 0 {
		n = 4
	}
	var out []model.HiddenCommit
	probes := 0
	var walk func(prefix string) error
	walk = func(prefix string) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if b.Limit > 0 && probes >= b.Limit {
			return nil
		}
		if len(prefix) == n {
			probes++
			ok, err := b.Probe(ctx, repo, prefix)
			if err != nil {
				return nil
			}
			if ok {
				out = append(out, model.HiddenCommit{Repo: repo, SHA: prefix, Source: "bruteforce"})
			}
			return nil
		}
		for _, d := range hexDigits {
			if b.Limit > 0 && probes >= b.Limit {
				return nil
			}
			if err := walk(prefix + string(d)); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(""); err != nil {
		return nil, fmt.Errorf("bruteforce %s: %w", repo, err)
	}
	return out, nil
}
