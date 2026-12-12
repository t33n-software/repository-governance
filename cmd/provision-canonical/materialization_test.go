package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/t33n-software/repository-governance/v2/internal/canonical"
)

func TestRunDryRunPlan(t *testing.T) {
	defer func() { planTenant = planTenantMaterials }()
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	planTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		return []canonical.Materialization{{Path: ".gitignore", Contents: []byte("core"), Source: "render gitignore core"}}, nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home", t.TempDir(), "--dry-run"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run --dry-run = %d (stderr: %s)", code, stderr.String())
	}
	out := stdout.String()
	if !strings.Contains(out, "Canonical provisioning plan: no files written (1)") ||
		!strings.Contains(out, "would write .gitignore (from render gitignore core)") {
		t.Fatalf("stdout = %q", out)
	}
}

func TestRunDryRunPlanError(t *testing.T) {
	defer func() { planTenant = planTenantMaterials }()
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	planTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		return nil, errors.New("boom")
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir(), "--dry-run"}, &stdout, &stderr); code != 1 {
		t.Fatalf("run --dry-run with a plan error = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "boom") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunConfirmationRequiredInANonInteractiveContext(t *testing.T) {
	defer func() { stdinIsTerminal = detectTerminal }()
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	stdinIsTerminal = func() bool { return false }
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir()}, &stdout, &stderr); code != 2 {
		t.Fatalf("run without a confirmation = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "requires an explicit confirmation") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunInteractiveConfirmationAccepts(t *testing.T) {
	defer func() {
		planTenant = planTenantMaterials
		applyTenant = applyTenantMaterials
		stdinIsTerminal = detectTerminal
		stdinReader = os.Stdin
	}()
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	stdinIsTerminal = func() bool { return true }
	stdinReader = strings.NewReader("y\n")
	planTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		return []canonical.Materialization{{Path: ".gitignore", Source: "render gitignore core"}}, nil
	}
	applied := false
	applyTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		applied = true
		return []canonical.Materialization{{Path: ".gitignore"}}, nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir()}, &stdout, &stderr); code != 0 {
		t.Fatalf("run with an accepted confirmation = %d (stderr: %s)", code, stderr.String())
	}
	if !applied {
		t.Fatal("the apply seam was not invoked")
	}
	out := stdout.String()
	if !strings.Contains(out, "Apply the provisioning? [y/N] ") || !strings.Contains(out, "Canonical provisioning: PASS (1 files written)") {
		t.Fatalf("stdout = %q", out)
	}
}

func TestRunInteractiveConfirmationDeclines(t *testing.T) {
	defer func() {
		planTenant = planTenantMaterials
		applyTenant = applyTenantMaterials
		stdinIsTerminal = detectTerminal
		stdinReader = os.Stdin
	}()
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	stdinIsTerminal = func() bool { return true }
	stdinReader = strings.NewReader("n\n")
	planTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		return []canonical.Materialization{{Path: ".gitignore"}}, nil
	}
	applyTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		return nil, errors.New("must not run")
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir()}, &stdout, &stderr); code != 2 {
		t.Fatalf("run with a declined confirmation = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "the confirmation was declined") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunInteractivePlanError(t *testing.T) {
	defer func() { planTenant = planTenantMaterials; stdinIsTerminal = detectTerminal }()
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	stdinIsTerminal = func() bool { return true }
	planTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		return nil, errors.New("boom")
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir()}, &stdout, &stderr); code != 1 {
		t.Fatalf("run with an interactive plan error = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "boom") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunApplyError(t *testing.T) {
	defer func() { applyTenant = applyTenantMaterials }()
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	applyTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		return nil, errors.New("boom")
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir(), "--yes"}, &stdout, &stderr); code != 1 {
		t.Fatalf("run with an apply error = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "boom") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunApplySuccess(t *testing.T) {
	defer func() { applyTenant = applyTenantMaterials }()
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	applyTenant = func(_ canonical.Provisioner, bindings canonical.Bindings) ([]canonical.Materialization, error) {
		if bindings.Home.Repository != "t33n-software/repository-governance" {
			t.Fatalf("Home.Repository = %q", bindings.Home.Repository)
		}
		return []canonical.Materialization{{Path: ".gitignore"}, {Path: ".github/CODEOWNERS"}}, nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir(), "--yes"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "wrote .gitignore") || !strings.Contains(stdout.String(), "Canonical provisioning: PASS (2 files written)") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestPlanTenantDelegation(t *testing.T) {
	// The default planning seam invokes the provisioner's Plan; the failing
	// read seam surfaces its error through the delegation.
	provisioner := canonical.Provisioner{
		ReadHome:    func(string) ([]byte, error) { return nil, errors.New("boom") },
		ReadTenant:  func(string) ([]byte, error) { return nil, fs.ErrNotExist },
		WriteTenant: func(string, []byte) error { return errors.New("boom") },
	}
	if _, err := planTenantMaterials(provisioner, canonical.Bindings{}); err == nil {
		t.Fatal("expected the delegated plan error")
	}
}

func TestApplyTenantDelegation(t *testing.T) {
	provisioner := canonical.Provisioner{
		ReadHome:    func(string) ([]byte, error) { return nil, errors.New("boom") },
		ReadTenant:  func(string) ([]byte, error) { return nil, fs.ErrNotExist },
		WriteTenant: func(string, []byte) error { return errors.New("boom") },
	}
	if _, err := applyTenantMaterials(provisioner, canonical.Bindings{}); err == nil {
		t.Fatal("expected the delegated apply error")
	}
}

func TestRunAcceptsTheProvenanceFlag(t *testing.T) {
	defer func() { planTenant = planTenantMaterials }()
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	planTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		return nil, nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir(), "--provenance-home", "prov=" + t.TempDir(), "--dry-run"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d, want 0 (stderr: %s)", code, stderr.String())
	}
}

func TestDetectTerminal(t *testing.T) {
	// The production terminal detection runs against the test runner's real
	// standard input: it reports a terminal exactly when the mode marks a
	// character device and the stat call succeeds.
	info, err := os.Stdin.Stat()
	if err != nil {
		t.Skipf("standard input is not statable: %v", err)
	}
	want := info.Mode()&os.ModeCharDevice != 0
	if detectTerminal() != want {
		t.Fatalf("detectTerminal = %v, want %v", !want, want)
	}
}
