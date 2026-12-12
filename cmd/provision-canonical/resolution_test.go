package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/t33n-software/repository-governance/v2/internal/canonical"
)

// homeRequirePinning is the tenant tooling module that pins the addressable
// home major; the require line is the fact owner of the module identity.
const homeRequirePinning = "module example.com/tenant/tools\n\ngo 1.26.6\n\nrequire github.com/t33n-software/repository-governance/v2 v2.0.1\n"

// writeToolsModule binds the tenant tooling module inside a temporary tenant.
func writeToolsModule(t *testing.T, dir, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "tools"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tools", "go.mod"), []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRunHomeResolutionError(t *testing.T) {
	defer func() { resolveHome = canonical.ResolveModuleDir }()
	resolveHome = func(context.Context, string, string) (string, error) {
		return "", errors.New("no module")
	}
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	writeToolsModule(t, dir, homeRequirePinning)
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir}, &stdout, &stderr); code != 1 {
		t.Fatalf("run with a home resolution error = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "no module") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunHomeResolutionResolvesTheAddressedMajor(t *testing.T) {
	// The resolver reads the home module identity from the tenant's pinned
	// tooling module, never from the hosting identity: the require line
	// carries the exact addressable major including its version suffix.
	defer func() {
		resolveHome = canonical.ResolveModuleDir
		planTenant = planTenantMaterials
	}()
	var resolved string
	resolveHome = func(_ context.Context, dir, module string) (string, error) {
		resolved = module
		return dir, nil
	}
	planTenant = func(canonical.Provisioner, canonical.Bindings) ([]canonical.Materialization, error) {
		return nil, nil
	}
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	writeToolsModule(t, dir, homeRequirePinning)
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--dry-run"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d (stderr: %s)", code, stderr.String())
	}
	if resolved != "github.com/t33n-software/repository-governance/v2" {
		t.Fatalf("the resolver addressed %q", resolved)
	}
}

func TestRunHomeResolutionFailsClosedWithoutTheHomePin(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	writeToolsModule(t, dir, "module example.com/tenant/tools\n\ngo 1.26.6\n")
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--dry-run"}, &stdout, &stderr); code != 1 {
		t.Fatalf("run = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "does not pin the home module") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunHomeResolutionFailsClosedOnAnUnreadableToolingModule(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, minimalBindings())
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--dry-run"}, &stdout, &stderr); code != 1 {
		t.Fatalf("run = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "read the tenant tooling module") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunTerritoryResolutionError(t *testing.T) {
	// A toolchain binding without the territory flag is a fail-closed
	// resolution error: the config topics would claim writes no seam carries.
	dir := t.TempDir()
	writeManifest(t, dir, toolchainBindingsManifest())
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir()}, &stdout, &stderr); code != 1 {
		t.Fatalf("run without the territory flag = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "the binding manifest binds a toolchain section; pass --territory-home <path>") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunTerritoryFlagWins(t *testing.T) {
	defer func() { planTenant = planTenantMaterials }()
	territory := t.TempDir()
	if err := os.WriteFile(filepath.Join(territory, "probe.txt"), []byte("territory"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeManifest(t, dir, toolchainBindingsManifest())
	var probed string
	planTenant = func(provisioner canonical.Provisioner, bindings canonical.Bindings) ([]canonical.Materialization, error) {
		contents, err := provisioner.ReadTerritory("probe.txt")
		if err != nil {
			return nil, err
		}
		probed = string(contents)
		return nil, nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir(), "--territory-home", territory, "--dry-run"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run = %d (stderr: %s)", code, stderr.String())
	}
	if probed != "territory" {
		t.Fatalf("the territory seam read %q", probed)
	}
}

func TestRunTerritoryAssignmentForm(t *testing.T) {
	defer func() { planTenant = planTenantMaterials }()
	territory := t.TempDir()
	if err := os.WriteFile(filepath.Join(territory, "probe.txt"), []byte("territory"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeManifest(t, dir, toolchainBindingsManifest())
	var probed string
	planTenant = func(provisioner canonical.Provisioner, bindings canonical.Bindings) ([]canonical.Materialization, error) {
		contents, err := provisioner.ReadTerritory("probe.txt")
		if err != nil {
			return nil, err
		}
		probed = string(contents)
		return nil, nil
	}
	var stdout, stderr strings.Builder
	if code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir(), "--territory-home=" + territory, "--dry-run"}, &stdout, &stderr); code != 0 {
		t.Fatalf("run with the assignment form = %d (stderr: %s)", code, stderr.String())
	}
	if probed != "territory" {
		t.Fatalf("the territory seam read %q", probed)
	}
}

func TestRunProvenanceResolutionFailsClosed(t *testing.T) {
	dir := t.TempDir()
	writeManifest(t, dir, compositionToolchainManifest())
	var stdout, stderr strings.Builder
	code := run(context.Background(), []string{"--repo=" + dir, "--home=" + t.TempDir(), "--territory-home=" + t.TempDir(), "--dry-run"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run = %d, want 1 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "pass --provenance-home prov=<path>") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestResolveProvenanceRoots(t *testing.T) {
	composition := canonical.ArtifactBinding{
		Family:    "vscodeignore",
		Path:      ".vscodeignore",
		SHA256:    strings.Repeat("a", 64),
		Home:      "prov",
		Fragments: []string{"core", "node/core"},
	}
	t.Run("no toolchain binding resolves empty", func(t *testing.T) {
		if err := resolveProvenanceRoots(map[string]string{}, canonical.Bindings{}); err != nil {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a byte-identity artifact needs no provenance home", func(t *testing.T) {
		bindings := canonical.Bindings{Toolchain: &canonical.ToolchainBindings{Artifacts: []canonical.ArtifactBinding{{Family: "tsconfig", Path: "tsconfig.base.json", SHA256: strings.Repeat("b", 64)}}}}
		if err := resolveProvenanceRoots(map[string]string{}, bindings); err != nil {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a composition binding without the checkout fails closed", func(t *testing.T) {
		bindings := canonical.Bindings{Toolchain: &canonical.ToolchainBindings{Artifacts: []canonical.ArtifactBinding{composition}}}
		if err := resolveProvenanceRoots(map[string]string{}, bindings); err == nil || !strings.Contains(err.Error(), "--provenance-home prov=<path>") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a bound composition home passes", func(t *testing.T) {
		bindings := canonical.Bindings{Toolchain: &canonical.ToolchainBindings{Artifacts: []canonical.ArtifactBinding{composition}}}
		if err := resolveProvenanceRoots(map[string]string{"prov": t.TempDir()}, bindings); err != nil {
			t.Fatalf("err = %v", err)
		}
	})
}
