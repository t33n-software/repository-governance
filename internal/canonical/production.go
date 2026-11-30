package canonical

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// NewVerifier binds the production seams of a Verifier: os-backed file reads
// rooted at the tenant, home, and territory trees, os-backed reads rooted at
// the operator-bound provenance-home checkouts, and the Go toolchain module
// resolution.
func NewVerifier(tenantRoot, homeRoot, territoryRoot string, provenanceRoots map[string]string, stdout, stderr io.Writer) Verifier {
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	return Verifier{
		TenantRoot: tenantRoot,
		ReadTenant: func(path string) ([]byte, error) {
			return os.ReadFile(filepath.Join(tenantRoot, filepath.FromSlash(path)))
		},
		ReadHome: func(path string) ([]byte, error) {
			return os.ReadFile(filepath.Join(homeRoot, filepath.FromSlash(path)))
		},
		ReadProvenance: func(home, path string) ([]byte, error) {
			root, bound := provenanceRoots[home]
			if !bound {
				return nil, fmt.Errorf("the provenance home %q carries no checkout root", home)
			}
			return os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		},
		ReadTerritory: func(path string) ([]byte, error) {
			return os.ReadFile(filepath.Join(territoryRoot, filepath.FromSlash(path)))
		},
		ReadModule: func(dir, path string) ([]byte, error) {
			return os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
		},
		ListTenant: func(path string) ([]fs.DirEntry, error) {
			return listEntries(filepath.Join(tenantRoot, filepath.FromSlash(path)))
		},
		ListModule: func(dir, path string) ([]fs.DirEntry, error) {
			return listEntries(filepath.Join(dir, filepath.FromSlash(path)))
		},
		ResolveModule: ResolveModuleDir,
		RunTool: func(ctx context.Context, dir string, args ...string) (string, error) {
			output, err := commandOutput(ctx, dir, "go", args...)
			return string(output), err
		},
		Stdout: stdout,
		Stderr: stderr,
	}
}

// listEntries returns the directory entries of a directory, files and
// subdirectories alike; the consumers decide which entries are meaningful.
func listEntries(dir string) ([]fs.DirEntry, error) {
	return os.ReadDir(dir)
}

// commandOutput is the production process execution of the module resolution.
func commandOutput(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, name, args...)
	command.Dir = dir
	return command.CombinedOutput()
}

// execOutput is the process seam of the module resolution.
var execOutput = commandOutput

// ResolveModuleDir resolves a module's cache directory within a tooling
// module directory through the Go toolchain. The resolution never trusts a
// warm module cache: it downloads the module through the integrity-pinned
// channel of the tooling module (go.sum) before querying its directory, so
// the verifier runs identically in cold-cache environments such as CI lanes.
// Convention: docs/conventions/verification/self-sufficient-module-resolution.md
func ResolveModuleDir(ctx context.Context, dir, module string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// The download must precede the directory query: go list -m reports an
	// empty Dir for a required module that is not yet present in the module
	// cache, which is the default state of a fresh CI lane.
	if output, err := execOutput(ctx, dir, "go", "mod", "download", module); err != nil {
		return "", fmt.Errorf("go mod download %s: %w (%s)", module, err, strings.TrimSpace(string(output)))
	}
	output, err := execOutput(ctx, dir, "go", "list", "-m", "-f", "{{.Dir}}", module)
	if err != nil {
		return "", fmt.Errorf("go list -m %s: %w (%s)", module, err, strings.TrimSpace(string(output)))
	}
	resolved := strings.TrimSpace(string(output))
	if resolved == "" {
		return "", fmt.Errorf("go list -m %s returned no directory", module)
	}
	return resolved, nil
}
