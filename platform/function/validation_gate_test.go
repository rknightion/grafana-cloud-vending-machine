package main

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestValidationRejectsBrokenMonitoringOverlay(t *testing.T) {
	repo := coverageRepositoryRoot(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", filepath.Join("testdata", "validation-gate.sh"), repo, t.TempDir())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("validation gate probe: %v\n%s", err, out)
	}
}

func TestPublicReleaseScanHistory(t *testing.T) {
	repo := coverageRepositoryRoot(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", filepath.Join("testdata", "public-release-history.sh"), repo, t.TempDir())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("public-release scan probe: %v\n%s", err, out)
	}
}
