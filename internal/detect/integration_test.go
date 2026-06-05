//go:build integration

package detect

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Requires a real trufflehog binary on PATH. Run: go test -tags=integration ./internal/detect/
func TestExecScannerFindsSyntheticSecret(t *testing.T) {
	dir := t.TempDir()
	content := "AKIAIOSFODNN7EXAMPLE\naws_secret=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY\n"
	if err := os.WriteFile(filepath.Join(dir, "creds.txt"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	lines, err := ExecScanner{}.Scan(context.Background(), dir, false)
	if err != nil {
		t.Fatalf("scan failed (is trufflehog installed?): %v", err)
	}
	if len(lines) == 0 {
		t.Fatal("expected at least one detection from synthetic AWS key")
	}
}
