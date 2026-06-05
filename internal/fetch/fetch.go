// Package fetch retrieves dangling commit patches and parses author metadata.
package fetch

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/abdulkarim/revenant/internal/model"
)

// Getter is the subset of githubclient.Client this package needs.
type Getter interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

// Result is a fetched commit: the raw patch plus a populated Occurrence.
type Result struct {
	Patch      []byte
	Occurrence model.Occurrence
}

// Fetcher retrieves commit patches.
type Fetcher struct{ g Getter }

// New builds a Fetcher.
func New(g Getter) *Fetcher { return &Fetcher{g: g} }

// gitDateLayout matches the RFC2822-ish Date header in a .patch.
const gitDateLayout = "Mon, 2 Jan 2006 15:04:05 -0700"

// Fetch downloads the .patch for (repo, sha) and parses author/date.
func (f *Fetcher) Fetch(ctx context.Context, repo model.RepoRef, sha string) (Result, error) {
	url := fmt.Sprintf("https://github.com/%s/%s/commit/%s.patch", repo.Owner, repo.Name, sha)
	body, err := f.g.Get(ctx, url)
	if err != nil {
		return Result{}, err
	}
	occ := model.Occurrence{Repo: repo, SHA: sha}
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "From: "):
			name, email := parseFrom(strings.TrimPrefix(line, "From: "))
			occ.AuthorName, occ.AuthorEmail = name, email
		case strings.HasPrefix(line, "Date: "):
			if t, err := time.Parse(gitDateLayout, strings.TrimPrefix(line, "Date: ")); err == nil {
				occ.CommittedAt = t
			}
		}
		if line == "" {
			break
		}
	}
	return Result{Patch: body, Occurrence: occ}, nil
}

// parseFrom splits `Name <email>` into its parts.
func parseFrom(s string) (name, email string) {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "<"); i >= 0 {
		name = strings.TrimSpace(s[:i])
		email = strings.Trim(strings.TrimSpace(s[i:]), "<>")
		return name, email
	}
	return s, ""
}
