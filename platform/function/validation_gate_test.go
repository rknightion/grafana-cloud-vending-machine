package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

func TestPublicReleaseScanRejectsForbiddenFilenames(t *testing.T) {
	repo := coverageRepositoryRoot(t)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	dir := t.TempDir()
	if out, err := exec.CommandContext(ctx, "git", "init", "--quiet", "--template=", dir).CombinedOutput(); err != nil {
		t.Fatalf("initialise fixture: %v\n%s", err, out)
	}
	// Enough paths to require multiple writes from the filename search.
	for i := range 512 {
		subdir := filepath.Join(dir, fmt.Sprintf("case-%03d-%s", i, strings.Repeat("sample-", 30)))
		if err := os.Mkdir(subdir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(subdir, ".env"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.CommandContext(ctx, "bash", filepath.Join(repo, "scripts", "public-release-scan.sh"))
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(), "GCVM_IDENTIFIER_PATTERN=synthetic_history_marker")
	out, err := cmd.CombinedOutput()
	var failure *exec.ExitError
	if !errors.As(err, &failure) || failure.ExitCode() != 1 || !strings.Contains(string(out), "found forbidden file name .env") {
		t.Fatalf("expected forbidden filenames to fail with exit 1, got %v\n%s", err, out)
	}
}
