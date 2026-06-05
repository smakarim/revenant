// Package fetch retrieves commit contents (including dangling/force-pushed
// commits, which GitHub still serves by SHA) and parses author metadata.
package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/smakarim/revenant/internal/model"
)

// Getter is the subset of githubclient.Client this package needs.
type Getter interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

// Result is a fetched commit: its reconstructed diff text plus a populated Occurrence.
type Result struct {
	Patch      []byte
	Occurrence model.Occurrence
}

// Fetcher retrieves commits.
type Fetcher struct{ g Getter }

// New builds a Fetcher.
func New(g Getter) *Fetcher { return &Fetcher{g: g} }

type commitJSON struct {
	Commit struct {
		Author struct {
			Name  string `json:"name"`
			Email string `json:"email"`
			Date  string `json:"date"`
		} `json:"author"`
	} `json:"commit"`
	Files []struct {
		Filename string `json:"filename"`
		Patch    string `json:"patch"`
	} `json:"files"`
}

// Fetch retrieves the commit via the GitHub API (which resolves dangling commits
// by SHA and works keyless for public repos / authed for private), returning the
// reconstructed per-file diff text and the author/date for correlation.
func (f *Fetcher) Fetch(ctx context.Context, repo model.RepoRef, sha string) (Result, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/commits/%s", repo.Owner, repo.Name, sha)
	body, err := f.g.Get(ctx, url)
	if err != nil {
		return Result{}, err
	}
	var c commitJSON
	if err := json.Unmarshal(body, &c); err != nil {
		return Result{}, fmt.Errorf("fetch: decode commit %s: %w", sha, err)
	}
	var b strings.Builder
	for _, fl := range c.Files {
		if fl.Patch == "" {
			continue
		}
		b.WriteString("--- ")
		b.WriteString(fl.Filename)
		b.WriteString("\n")
		b.WriteString(fl.Patch)
		b.WriteString("\n")
	}
	occ := model.Occurrence{
		Repo:        repo,
		SHA:         sha,
		AuthorName:  c.Commit.Author.Name,
		AuthorEmail: c.Commit.Author.Email,
	}
	if t, err := time.Parse(time.RFC3339, c.Commit.Author.Date); err == nil {
		occ.CommittedAt = t
	}
	return Result{Patch: []byte(b.String()), Occurrence: occ}, nil
}
