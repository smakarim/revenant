// Package enumerate widens a target into the full set of repos and gists to scan:
// a user's gists, and (opt-in) an org's members' personal repos and gists.
package enumerate

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/smakarim/revenant/internal/model"
	"github.com/smakarim/revenant/internal/target"
)

// Options controls how far enumeration reaches.
type Options struct {
	Members bool // sweep an org's members' repos + gists
	Gists   bool // scan in-scope users' gists
}

// Enumerate resolves the base repos, then widens with member repos and user gists
// per opts. Sub-listing errors are tolerated (skipped), never fatal.
func Enumerate(ctx context.Context, g target.Getter, spec target.Spec, opts Options) ([]model.RepoRef, []model.GistRef, error) {
	repos, err := target.Resolve(ctx, g, spec)
	if err != nil {
		return nil, nil, err
	}

	var users []string
	switch {
	case spec.User != "":
		users = []string{spec.User}
	case spec.Org != "" && opts.Members:
		members, _ := listOrgMembers(ctx, g, spec.Org)
		users = members
		for _, m := range members {
			mrepos, err := target.Resolve(ctx, g, target.Spec{User: m})
			if err != nil {
				continue
			}
			repos = append(repos, mrepos...)
		}
	}

	var gists []model.GistRef
	if opts.Gists {
		for _, u := range users {
			ug, err := listUserGists(ctx, g, u)
			if err != nil {
				continue
			}
			gists = append(gists, ug...)
		}
	}

	return dedupRepos(repos), gists, nil
}

type memberJSON struct {
	Login string `json:"login"`
}

func listOrgMembers(ctx context.Context, g target.Getter, org string) ([]string, error) {
	var out []string
	for page := 1; ; page++ {
		url := fmt.Sprintf("https://api.github.com/orgs/%s/members?per_page=100&page=%d", org, page)
		body, err := g.Get(ctx, url)
		if err != nil {
			return out, err
		}
		var members []memberJSON
		if err := json.Unmarshal(body, &members); err != nil {
			return out, err
		}
		if len(members) == 0 {
			break
		}
		for _, m := range members {
			if m.Login != "" {
				out = append(out, m.Login)
			}
		}
	}
	return out, nil
}

type gistJSON struct {
	ID    string `json:"id"`
	Owner struct {
		Login string `json:"login"`
	} `json:"owner"`
}

func listUserGists(ctx context.Context, g target.Getter, user string) ([]model.GistRef, error) {
	var out []model.GistRef
	for page := 1; ; page++ {
		url := fmt.Sprintf("https://api.github.com/users/%s/gists?per_page=100&page=%d", user, page)
		body, err := g.Get(ctx, url)
		if err != nil {
			return out, err
		}
		var gists []gistJSON
		if err := json.Unmarshal(body, &gists); err != nil {
			return out, err
		}
		if len(gists) == 0 {
			break
		}
		for _, gi := range gists {
			if gi.ID == "" {
				continue
			}
			owner := gi.Owner.Login
			if owner == "" {
				owner = user
			}
			out = append(out, model.GistRef{Owner: owner, ID: gi.ID})
		}
	}
	return out, nil
}

func dedupRepos(in []model.RepoRef) []model.RepoRef {
	seen := map[string]bool{}
	var out []model.RepoRef
	for _, r := range in {
		k := r.String()
		if !seen[k] {
			seen[k] = true
			out = append(out, r)
		}
	}
	return out
}
