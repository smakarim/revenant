package detect

import (
	"context"
	"testing"
)

func TestExecScannerMissingBinaryErrors(t *testing.T) {
	s := ExecScanner{Binary: "definitely-not-a-real-binary-xyz"}
	_, err := s.Scan(context.Background(), t.TempDir(), false)
	if err == nil {
		t.Fatal("expected error when trufflehog binary is missing")
	}
}
