// Command verify-canonical is the conformance verifier of the
// repository-governance home. It proves a tenant's canonical bindings
// fail-closed: caller hashes and pins, canonical file equality, CODEOWNERS
// and conventions README materialization, config-seam conformance,
// capability-pack resolution
// against the registry at the tenant's pinned tool stand, tool-pin admission,
// and the license content proof through the tenant-pinned hub CLI.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/t33n-software/repository-governance/v2/internal/canonical"
)

// bindingsFileName is the canonical tenant binding manifest name.
const bindingsFileName = "repo-bindings.json"

// version is the build-stamped tool version.
var version = "dev"

var (
	exitProcess = os.Exit
	commandArgs = os.Args
	readFile    = os.ReadFile
	verify      = verifyTenant
	resolveHome = canonical.ResolveModuleDir
	newVerifier = canonical.NewVerifier
)

func main() {
	exitProcess(run(context.Background(), commandArgs[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	root := "."
	home := ""
	territory := ""
	provenance := map[string]string{}
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--version":
			fmt.Fprintf(stdout, "verify-canonical %s\n", version)
			return 0
		case arg == "--provenance-home":
			value, ok := flagValue(args, &index)
			if !ok {
				usage(stderr)
				return 2
			}
			if err := bindProvenanceHome(provenance, value); err != nil {
				fmt.Fprintf(stderr, "verify-canonical: %v\n", err)
				return 2
			}
		case arg == "--repo" || arg == "--home" || arg == "--territory-home":
			value, ok := flagValue(args, &index)
			if !ok {
				usage(stderr)
				return 2
			}
			switch arg {
			case "--repo":
				root = value
			case "--home":
				home = value
			default:
				territory = value
			}
		case strings.HasPrefix(arg, "--provenance-home="):
			if err := bindProvenanceHome(provenance, strings.TrimPrefix(arg, "--provenance-home=")); err != nil {
				fmt.Fprintf(stderr, "verify-canonical: %v\n", err)
				return 2
			}
		case strings.HasPrefix(arg, "--repo="):
			root = strings.TrimPrefix(arg, "--repo=")
		case strings.HasPrefix(arg, "--home="):
			home = strings.TrimPrefix(arg, "--home=")
		case strings.HasPrefix(arg, "--territory-home="):
			territory = strings.TrimPrefix(arg, "--territory-home=")
		default:
			usage(stderr)
			return 2
		}
	}

	bindings, code := decodeTenantBindings(root, stderr)
	if code != 0 {
		return code
	}

	homeRoot, err := resolveHomeRoot(ctx, root, home, bindings)
	if err != nil {
		fmt.Fprintf(stderr, "verify-canonical: %v\n", err)
		return 1
	}
	territoryRoot, err := resolveTerritoryRoot(territory, bindings)
	if err != nil {
		fmt.Fprintf(stderr, "verify-canonical: %v\n", err)
		return 1
	}
	if err := resolveProvenanceRoots(provenance, bindings); err != nil {
		fmt.Fprintf(stderr, "verify-canonical: %v\n", err)
		return 1
	}

	verifier := newVerifier(root, homeRoot, territoryRoot, provenance, stdout, stderr)
	findings := verify(ctx, verifier, bindings)
	if !verifier.Report(findings) {
		return 1
	}
	return 0
}

// usage writes the canonical usage line.
func usage(stderr io.Writer) {
	fmt.Fprintf(stderr, "usage: verify-canonical [--repo <path>] [--home <path>] [--territory-home <path>] [--provenance-home <name>=<path>]... [--version]\n")
}

// bindProvenanceHome parses one provenance-home binding of the form
// name=path; any other form is a usage error.
func bindProvenanceHome(roots map[string]string, value string) error {
	name, root, found := strings.Cut(value, "=")
	if !found || name == "" || root == "" {
		return fmt.Errorf("the provenance home binding must be name=path: %q", value)
	}
	roots[name] = root
	return nil
}

// resolveProvenanceRoots binds the provenance-home checkouts fail-closed:
// every composition binding of the manifest must find the checkout of its
// provenance home, because the composition proofs read the fragment bytes
// from that tree.
func resolveProvenanceRoots(provenance map[string]string, bindings canonical.Bindings) error {
	if bindings.Toolchain == nil {
		return nil
	}
	for _, artifact := range bindings.Toolchain.Artifacts {
		if len(artifact.Fragments) == 0 {
			continue
		}
		if _, bound := provenance[artifact.Home]; !bound {
			return fmt.Errorf("the binding manifest binds a composition of the family %q; pass --provenance-home %s=<path>", artifact.Family, artifact.Home)
		}
	}
	return nil
}

// flagValue consumes the value of a space-separated flag form, advancing the
// argument index; a flag without a following value is a usage error.
func flagValue(args []string, index *int) (string, bool) {
	if *index+1 >= len(args) {
		return "", false
	}
	*index = *index + 1
	return args[*index], true
}

// decodeTenantBindings reads and strictly decodes the tenant's binding
// manifest.
func decodeTenantBindings(root string, stderr io.Writer) (canonical.Bindings, int) {
	contents, err := readFile(filepath.Join(root, bindingsFileName))
	if err != nil {
		fmt.Fprintf(stderr, "verify-canonical: read %s: %v\n", bindingsFileName, err)
		return canonical.Bindings{}, 1
	}
	bindings, err := canonical.DecodeBindings(contents)
	if err != nil {
		fmt.Fprintf(stderr, "verify-canonical: %v\n", err)
		return canonical.Bindings{}, 1
	}
	return bindings, 0
}

// resolveHomeRoot binds the home tree: the explicit --home flag wins; without
// it, the home module is addressed through the identity the tenant's tooling
// module pins in its require line (fail-closed) and then resolved through the
// integrity-pinned tooling channel.
// Canonical source: docs/conventions/verification/home-module-address-derivation.md
func resolveHomeRoot(ctx context.Context, root, home string, bindings canonical.Bindings) (string, error) {
	if home != "" {
		return home, nil
	}
	toolsDir := filepath.Join(root, path.Dir(bindings.Tools.Module))
	toolsContents, err := readFile(filepath.Join(toolsDir, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("read the tenant tooling module: %w", err)
	}
	module, err := canonical.HomeModuleAddress(toolsContents, bindings.Home.Repository)
	if err != nil {
		return "", err
	}
	return resolveHome(ctx, toolsDir, module)
}

// resolveTerritoryRoot binds the territory tree: the explicit
// --territory-home flag wins; a tenant that binds a toolchain section
// without the flag is a fail-closed resolution error, because the config
// topics would otherwise claim proofs no seam carries.
func resolveTerritoryRoot(territory string, bindings canonical.Bindings) (string, error) {
	if territory != "" {
		return territory, nil
	}
	if bindings.Toolchain != nil {
		return "", fmt.Errorf("the binding manifest binds a toolchain section; pass --territory-home <path>")
	}
	return "", nil
}

// verifyTenant is the default verification seam.
func verifyTenant(ctx context.Context, verifier canonical.Verifier, bindings canonical.Bindings) []canonical.Finding {
	return verifier.Verify(ctx, bindings)
}
