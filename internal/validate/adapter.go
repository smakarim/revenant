package validate

import (
	"context"
	"os"
	"path/filepath"

	"github.com/abdulkarim/revenant/internal/detect"
	"github.com/abdulkarim/revenant/internal/model"
)

// NewTruffleHogVerifier verifies one secret by writing it to a temp file and
// running the verifying scanner; a non-empty verified result means it is live.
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
		lines, err := s.Scan(ctx, dir, true)
		if err != nil {
			return false, err
		}
		return len(lines) > 0, nil
	}
}
