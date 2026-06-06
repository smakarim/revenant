// Package correlate dedups secrets into findings and assigns blast-radius scores.
package correlate

import (
	"context"
	"sort"
	"strings"

	"github.com/smakarim/revenant/internal/model"
)

// Weights tune the blast-radius score. Community-tunable via config later.
type Weights struct {
	Verified      float64            // added when the secret is confirmed live (dominant)
	PerAuthor     float64            // added per distinct author (spread)
	PerOccurrence float64            // added per occurrence
	TypeSeverity  map[string]float64 // per-detector severity bump
}

// DefaultWeights returns sensible defaults.
func DefaultWeights() Weights {
	return Weights{
		Verified:      100,
		PerAuthor:     10,
		PerOccurrence: 2,
		TypeSeverity: map[string]float64{
			"AWS":    50,
			"Github": 50, // TruffleHog's detector name is "Github", not "GitHub"
			"Stripe": 20,
		},
	}
}

// Correlate groups candidates by secret value and returns scored findings,
// sorted by descending score.
func Correlate(_ context.Context, cands []model.Candidate, w Weights) []model.Finding {
	groups := map[string]*model.Finding{}
	authors := map[string]map[string]bool{}
	for _, c := range cands {
		f, ok := groups[c.Raw]
		if !ok {
			f = &model.Finding{SecretType: c.SecretType, Verified: c.Verified}
			groups[c.Raw] = f
			authors[c.Raw] = map[string]bool{}
		}
		f.Verified = f.Verified || c.Verified
		if f.Capabilities == "" && c.Capabilities != "" {
			f.Capabilities = c.Capabilities
		}
		f.Occurrences = append(f.Occurrences, c.Occurrence)
		if c.Occurrence.AuthorEmail != "" {
			authors[c.Raw][strings.ToLower(c.Occurrence.AuthorEmail)] = true
		}
		if f.FirstSeen.IsZero() || (!c.Occurrence.CommittedAt.IsZero() && c.Occurrence.CommittedAt.Before(f.FirstSeen)) {
			f.FirstSeen = c.Occurrence.CommittedAt
		}
		if c.Occurrence.CommittedAt.After(f.LastSeen) {
			f.LastSeen = c.Occurrence.CommittedAt
		}
	}
	out := make([]model.Finding, 0, len(groups))
	for raw, f := range groups {
		f.DistinctAuthors = len(authors[raw])
		f.Score = score(*f, w)
		out = append(out, *f)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].SecretType < out[j].SecretType
	})
	return out
}

func score(f model.Finding, w Weights) float64 {
	s := 0.0
	if f.Verified {
		s += w.Verified
	}
	s += float64(f.DistinctAuthors) * w.PerAuthor
	s += float64(len(f.Occurrences)) * w.PerOccurrence
	s += w.TypeSeverity[f.SecretType]
	return s
}
