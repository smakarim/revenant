package scan

import (
	"context"
	"testing"
)

func TestExecGitScannerMissingBinaryErrors(t *testing.T) {
	_, err := ExecGitScanner{Binary: "definitely-not-a-real-binary-xyz"}.ScanGit(context.Background(), "https://github.com/acme/web.git")
	if err == nil {
		t.Fatal("expected error when trufflehog binary is missing")
	}
}
