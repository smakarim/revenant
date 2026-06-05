// Package dork searches all of GitHub via the Code Search API using a parameterized
// dork corpus, returning the files (Hits) that match a target term/domain.
package dork

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/smakarim/revenant/internal/model"
)

// Hit is a single Code Search match: a file path in a repo.
type Hit struct {
	Repo model.RepoRef
	Path string
}

// Getter is the subset of githubclient.Client this package needs.
type Getter interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

// Expand substitutes {term} and {domain} in each template.
func Expand(templates []string, term, domain string) []string {
	out := make([]string, 0, len(templates))
	for _, tpl := range templates {
		q := strings.ReplaceAll(tpl, "{term}", term)
		q = strings.ReplaceAll(q, "{domain}", domain)
		out = append(out, q)
	}
	return out
}

// Corpus returns the built-in dork queries for a term (org/user name) and optional
// domain. Domain dorks are included only when domain != "".
func Corpus(term, domain string) []string {
	tpls := []string{
		`"{term}" filename:.env`,
		`"{term}" filename:.npmrc _auth`,
		`"{term}" filename:credentials`,
		`"{term}" filename:.git-credentials`,
		`"{term}" filename:wp-config.php`,
		`"{term}" AWS_SECRET_ACCESS_KEY`,
		`"{term}" "BEGIN RSA PRIVATE KEY"`,
		`"{term}" password`,
		`"{term}" api_key`,
		`"{term}" client_secret`,
		`org:{term} filename:.env`,
		`org:{term} AWS_SECRET_ACCESS_KEY`,
	}
	if domain != "" {
		tpls = append(tpls,
			`"{domain}" password`,
			`"{domain}" api_key`,
			`"{domain}" filename:.env`,
			`"{domain}" client_secret`,
		)
	}
	return Expand(tpls, term, domain)
}

// Searcher runs one Code Search query.
type Searcher interface {
	SearchCode(ctx context.Context, query string) ([]Hit, error)
}

// APISearcher queries GET /search/code.
type APISearcher struct {
	Get Getter
}

// SearchCode runs one query and returns its hits (malformed repo names skipped).
func (a *APISearcher) SearchCode(ctx context.Context, query string) ([]Hit, error) {
	u := "https://api.github.com/search/code?per_page=100&q=" + url.QueryEscape(query)
	body, err := a.Get.Get(ctx, u)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Items []struct {
			Path       string `json:"path"`
			Repository struct {
				FullName string `json:"full_name"`
			} `json:"repository"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, err
	}
	var hits []Hit
	for _, it := range resp.Items {
		ref, err := model.ParseRepoRef(it.Repository.FullName)
		if err != nil {
			continue
		}
		hits = append(hits, Hit{Repo: ref, Path: it.Path})
	}
	return hits, nil
}

// Hunt runs every query, dedups hits by repo+path, and caps total at maxHits
// (0 = uncapped). Returns truncated=true if the cap was reached. Per-query errors
// are skipped so one failing query doesn't abort the sweep.
func Hunt(ctx context.Context, s Searcher, queries []string, maxHits int) ([]Hit, bool) {
	seen := map[string]bool{}
	var out []Hit
	for _, q := range queries {
		hits, err := s.SearchCode(ctx, q)
		if err != nil {
			continue
		}
		for _, h := range hits {
			key := h.Repo.String() + "\x00" + h.Path
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, h)
			if maxHits > 0 && len(out) >= maxHits {
				return out, true
			}
		}
	}
	return out, false
}
