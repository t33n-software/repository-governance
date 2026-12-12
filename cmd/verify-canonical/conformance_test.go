package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/t33n-software/repository-governance/v2/internal/canonical"
)

func TestRunAcceptsTheEqualsTerritoryFlagForm(t *testing.T) {
	defer func() { verify = verifyTenant }()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repo-bindings.json"), []byte(minimalBindings()), 0o600); err != nil {
		t.Fatal(err)
	}
	verify = func(context.Context, canonical.Verifier, canonical.Bindings) []canonical.Finding {
		return nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir(), "--territory-home=" + t.TempDir()}, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d, want 0 (stderr: %s)", code, stderr.String())
	}
}

func TestRunSuccessWithTheSpaceSeparatedForm(t *testing.T) {
	defer func() { verify = verifyTenant }()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repo-bindings.json"), []byte(minimalBindings()), 0o600); err != nil {
		t.Fatal(err)
	}
	verify = func(context.Context, canonical.Verifier, canonical.Bindings) []canonical.Finding {
		return nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo", dir, "--home", t.TempDir()}, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "PASS") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunVerificationFailure(t *testing.T) {
	defer func() { verify = verifyTenant }()
	verify = func(context.Context, canonical.Verifier, canonical.Bindings) []canonical.Finding {
		return []canonical.Finding{{Check: "c", Detail: "d"}}
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repo-bindings.json"), []byte(minimalBindings()), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir()}, &stdout, &stderr); code != 1 {
		t.Fatalf("run with findings = %d, want 1", code)
	}
}

func TestRunSuccess(t *testing.T) {
	defer func() { verify = verifyTenant }()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repo-bindings.json"), []byte(minimalBindings()), 0o600); err != nil {
		t.Fatal(err)
	}
	verify = func(_ context.Context, _ canonical.Verifier, bindings canonical.Bindings) []canonical.Finding {
		if bindings.Home.Repository != "t33n-software/repository-governance" {
			t.Fatalf("Home.Repository = %q", bindings.Home.Repository)
		}
		return nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir()}, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "PASS") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunTerritoryHomeFlagIsAccepted(t *testing.T) {
	// The composite action invokes the space-separated form; the acceptance
	// of all three flags in that form is proven through the passing run.
	defer func() { verify = verifyTenant }()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repo-bindings.json"), []byte(minimalBindings()), 0o600); err != nil {
		t.Fatal(err)
	}
	verify = func(context.Context, canonical.Verifier, canonical.Bindings) []canonical.Finding {
		return nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo", dir, "--home", t.TempDir(), "--territory-home", t.TempDir()}, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "PASS") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunAcceptsTheProvenanceAssignmentForm(t *testing.T) {
	defer func() { verify = verifyTenant }()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "repo-bindings.json"), []byte(minimalBindings()), 0o600); err != nil {
		t.Fatal(err)
	}
	verify = func(context.Context, canonical.Verifier, canonical.Bindings) []canonical.Finding {
		return nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir(), "--provenance-home=prov=" + t.TempDir()}, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d, want 0 (stderr: %s)", code, stderr.String())
	}
}
