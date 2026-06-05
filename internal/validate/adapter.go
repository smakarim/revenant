package validate

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/smakarim/revenant/internal/detect"
	"github.com/smakarim/revenant/internal/model"
)

// NewTruffleHogVerifier verifies one secret by writing it to a temp file and
// running the verifying scanner. It returns true only when TruffleHog reports the
// credential as actually live (Verified=true) — NOT merely detected. (A secret
// that is detected but dead, e.g. a revoked or fake key, yields false.)
func NewTruffleHogVerifier(s detect.Scanner) Verifier {
	return func(ctx context.Context, c model.Candidate) (bool, error) {
		dir, err := os.MkdirTemp("", "revenant-verify-")
		if err != nil {
			return false, err
		}
		defer os.RemoveAll(dir)
		if err := os.WriteFile(filepath.Join(dir, "secret.txt"), []byte(c.Raw), 0o600); err != nil {
			return false, err
		}
		lines, err := s.Scan(ctx, dir, true) // verify=true
		if err != nil {
			return false, err
		}
		for _, line := range lines {
			var r struct {
				Verified bool `json:"Verified"`
			}
			if err := json.Unmarshal(line, &r); err == nil && r.Verified {
				return true, nil
			}
		}
		return false, nil
	}
}
