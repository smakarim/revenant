// Package keyintel enriches verified secret findings with a safe summary of what
// the live key can actually do (its blast radius).
package keyintel

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/smakarim/revenant/internal/model"
)

// Analyzer turns a raw secret into a safe capability summary (never the secret).
type Analyzer interface {
	Analyze(ctx context.Context, raw string) (string, error)
}

// GitHubAnalyzer probes /user with the found token and reports its scopes + identity.
type GitHubAnalyzer struct {
	HTTP    *http.Client
	BaseURL string // defaults to https://api.github.com
}

// Analyze authenticates to /user with the token and summarizes its scopes/identity.
func (g *GitHubAnalyzer) Analyze(ctx context.Context, raw string) (string, error) {
	base := g.BaseURL
	if base == "" {
		base = "https://api.github.com"
	}
	client := g.HTTP
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/user", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "token "+raw)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("github analyze: status %d", resp.StatusCode)
	}
	scopes := resp.Header.Get("X-OAuth-Scopes")
	var body struct {
		Login string `json:"login"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&body)
	summary := "user:" + body.Login
	if scopes != "" {
		summary += "; scopes: " + scopes
	} else {
		summary += "; scopes: (none / fine-grained)"
	}
	return summary, nil
}

// Enrich fills Capabilities for verified candidates whose SecretType has an
// analyzer, deduping by raw so each unique secret is analyzed at most once.
func Enrich(ctx context.Context, cands []model.Candidate, analyzers map[string]Analyzer) []model.Candidate {
	cache := map[string]string{}
	out := make([]model.Candidate, len(cands))
	for i, c := range cands {
		out[i] = c
		if !c.Verified {
			continue
		}
		a, ok := analyzers[c.SecretType]
		if !ok {
			continue
		}
		caps, cached := cache[c.Raw]
		if !cached {
			res, err := a.Analyze(ctx, c.Raw)
			if err != nil {
				cache[c.Raw] = ""
				continue
			}
			caps = res
			cache[c.Raw] = caps
		}
		if caps != "" {
			out[i].Capabilities = caps
		}
	}
	return out
}
