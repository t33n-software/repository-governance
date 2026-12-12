package main

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run --version = %d", code)
	}
	if !strings.Contains(stdout.String(), "provision-canonical") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestRunUsageError(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--bogus"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run --bogus = %d", code)
	}
}

func TestRunAcceptsTheSpaceSeparatedFlagForm(t *testing.T) {
	// The tenant invocation uses the space-separated form; the read error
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
	writeManifest(t, dir, "not json")
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("run with an invalid manifest = %d, want 1", code)
	}
}

func TestRunTerritoryFlagMissingValue(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--territory-home"}, &stdout, &stderr); code != 2 {
		t.Fatalf("run with a missing territory value = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "usage:") {
		t.Fatalf("stderr = %q", stderr.String())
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

func TestMain(t *testing.T) {
	defer func() { exitProcess = os.Exit; commandArgs = os.Args }()
	var code int
	exitProcess = func(c int) { code = c }
	commandArgs = []string{"provision-canonical", "--version"}
	main()
	if code != 0 {
		t.Fatalf("main exit = %d", code)
	}
}
