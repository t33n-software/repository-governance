package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/t33n-software/repository-governance/v2/internal/canonical"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run --version = %d", code)
	}
	if !strings.Contains(stdout.String(), "verify-canonical") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunUsageError(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--bogus"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run --bogus = %d, want 2", code)
	}
}

func TestRunAcceptsTheSpaceSeparatedFlagForm(t *testing.T) {
	// The composite action invokes the space-separated form; the read error
	// against an empty directory proves the flag was accepted.
	var stdout, stderr strings.Builder
	code := run(context.Background(), []string{"--repo", t.TempDir()}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run with the space-separated flag form = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "repo-bindings.json") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunRejectsAMissingFlagValue(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run with a missing flag value = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage:") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunRejectsAMissingTerritoryFlagValue(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--territory-home"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run with a missing territory flag value = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage:") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunManifestReadError(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run(context.Background(), []string{"--repo=" + t.TempDir()}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run with a missing manifest = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "repo-bindings.json") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunManifestDecodeError(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repo-bindings.json"), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("run with an invalid manifest = %d, want 1", code)
	}
}

func TestRunRejectsAMissingProvenanceFlagValue(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--provenance-home"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run with a missing provenance flag value = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage:") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunRejectsAMalformedProvenanceBinding(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--provenance-home=noequalsign"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run with a malformed provenance binding = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "must be name=path") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunRejectsAMalformedSpaceSeparatedProvenanceBinding(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--provenance-home", "noequalsign"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run with a malformed space-separated provenance binding = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "must be name=path") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestVerifyTenantDelegation(t *testing.T) {
	// The delegation invokes the verifier's Verify; the failing read seams
	// surface their findings through the delegation.
	verifier := canonical.Verifier{
		ReadTenant: func(path string) ([]byte, error) { return nil, errors.New("boom") },
		ReadHome:   func(path string) ([]byte, error) { return nil, errors.New("boom") },
		Stdout:     io.Discard,
		Stderr:     io.Discard,
	}
	findings := verifyTenant(context.Background(), verifier, canonical.Bindings{})
	if len(findings) == 0 {
		t.Fatal("expected the delegated findings")
	}
}

func TestMain(t *testing.T) {
	defer func() { exitProcess = os.Exit }()
	defer func() { commandArgs = os.Args }()
	var code int
	exitProcess = func(c int) { code = c }
	commandArgs = []string{"verify-canonical", "--version"}
	main()
	if code != 0 {
		t.Fatalf("main exit = %d", code)
	}
}
