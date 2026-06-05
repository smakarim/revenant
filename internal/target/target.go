// Package target resolves a user-supplied target into a concrete repo list.
package target

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/abdulkarim/revenant/internal/model"
)

// Getter is the subset of githubclient.Client this package needs.
type Getter interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

// Spec is exactly one of: Org, User, or Repos.
type Spec struct {
	Org   string
	User  string
	Repos []string // "owner/name" entries
}

type repoJSON struct {
	FullName string `json:"full_name"`
}

// Resolve turns a Spec into repo refs. Explicit Repos need no network.
func Resolve(ctx context.Context, g Getter, s Spec) ([]model.RepoRef, error) {
	if len(s.Repos) > 0 {
		out := make([]model.RepoRef, 0, len(s.Repos))
		for _, r := range s.Repos {
			ref, err := model.ParseRepoRef(r)
			if err != nil {
				return nil, err
			}
			out = append(out, ref)
		}
		return out, nil
	}
	var base string
	switch {
	case s.Org != "":
		base = fmt.Sprintf("https://api.github.com/orgs/%s/repos", s.Org)
	case s.User != "":
		base = fmt.Sprintf("https://api.github.com/users/%s/repos", s.User)
	default:
		return nil, fmt.Errorf("target: specify one of org, user, or repos")
	}
	var out []model.RepoRef
	for page := 1; ; page++ {
		url := fmt.Sprintf("%s?per_page=100&page=%d", base, page)
		body, err := g.Get(ctx, url)
		if err != nil {
			return nil, err
		}
		var repos []repoJSON
		if err := json.Unmarshal(body, &repos); err != nil {
			return nil, fmt.Errorf("target: decode page %d: %w", page, err)
		}
		if len(repos) == 0 {
			break
		}
		for _, r := range repos {
			ref, err := model.ParseRepoRef(r.FullName)
			if err != nil {
				continue
			}
			out = append(out, ref)
		}
	}
	return out, nil
}
