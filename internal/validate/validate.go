// Package validate verifies each unique secret once via a content-addressed cache.
package validate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/abdulkarim/revenant/internal/model"
)

// Verifier reports whether a candidate's secret is live. In production it writes
// the secret to a temp file and runs trufflehog with verification on.
type Verifier func(ctx context.Context, c model.Candidate) (bool, error)

func key(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// Verify marks each candidate Verified, calling the Verifier at most once per
// unique secret value (content-addressed cache).
func Verify(ctx context.Context, cands []model.Candidate, v Verifier) ([]model.Candidate, error) {
	cache := map[string]bool{}
	out := make([]model.Candidate, len(cands))
	for i, c := range cands {
		k := key(c.Raw)
		verified, ok := cache[k]
		if !ok {
			res, err := v(ctx, c)
			if err != nil {
				return nil, err
			}
			verified = res
			cache[k] = verified
		}
		c.Verified = verified
		out[i] = c
	}
	return out, nil
}
