// Command provision-canonical is the provisioning CLI of the
// repository-governance home: the write exposure of the canonical render
// core that cmd/verify-canonical proves with. It reads the tenant's
// repo-bindings.json, resolves the pinned home tree, renders every bound
// tenant surface — the byte-identical callers and canonical files, the
// composed gitignore governed region with the preserved project block, the
// materialized CODEOWNERS, the conventions README where bound, and, where
// the manifest binds the toolchain section, the pinned territory config
// artifacts, the rendered compositions of provenance-home fragment
// libraries, and the composed workspace document of the derived tool — proves every copied
// master, territory artifact, and rendered region against the manifest's
// recorded hashes fail-closed, and writes the proven materializations. The
// selection is reviewable, versioned manifest data; the CLI carries no
// selection flags.
package main

import (
	"bufio"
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
	exitProcess               = os.Exit
	commandArgs               = os.Args
	readFile                  = os.ReadFile
	resolveHome               = canonical.ResolveModuleDir
	newProvisioner            = canonical.NewProvisioner
	planTenant                = planTenantMaterials
	applyTenant               = applyTenantMaterials
	stdinIsTerminal           = detectTerminal
	stdinReader     io.Reader = os.Stdin
)

func main() {
	exitProcess(run(context.Background(), commandArgs[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	root := "."
	home := ""
	territory := ""
	provenance := map[string]string{}
	dryRun := false
	confirm := false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--version":
			fmt.Fprintf(stdout, "provision-canonical %s\n", version)
			return 0
		case arg == "--dry-run":
			dryRun = true
		case arg == "--yes":
			confirm = true
		case arg == "--provenance-home":
			value, ok := flagValue(args, &index)
			if !ok {
				usage(stderr)
				return 2
			}
			if err := bindProvenanceHome(provenance, value); err != nil {
				fmt.Fprintf(stderr, "provision-canonical: %v\n", err)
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
				fmt.Fprintf(stderr, "provision-canonical: %v\n", err)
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
		fmt.Fprintf(stderr, "provision-canonical: %v\n", err)
		return 1
	}
	territoryRoot, err := resolveTerritoryRoot(territory, bindings)
	if err != nil {
		fmt.Fprintf(stderr, "provision-canonical: %v\n", err)
		return 1
	}
	if err := resolveProvenanceRoots(provenance, bindings); err != nil {
		fmt.Fprintf(stderr, "provision-canonical: %v\n", err)
		return 1
	}

	provisioner := newProvisioner(root, homeRoot, territoryRoot, provenance)

	if dryRun {
		materials, err := planTenant(provisioner, bindings)
		if err != nil {
			fmt.Fprintf(stderr, "provision-canonical: %v\n", err)
			return 1
		}
		writePlan(stdout, materials)
		return 0
	}

	if !confirm {
		if !stdinIsTerminal() {
			fmt.Fprintln(stderr, "provision-canonical: provisioning mutates the working tree and requires an explicit confirmation in a non-interactive context")
			fmt.Fprintln(stderr, "pass --yes to confirm the mutation, or --dry-run to preview the plan")
			return 2
		}
		materials, err := planTenant(provisioner, bindings)
		if err != nil {
			fmt.Fprintf(stderr, "provision-canonical: %v\n", err)
			return 1
		}
		writePlan(stdout, materials)
		fmt.Fprint(stdout, "Apply the provisioning? [y/N] ")
		answer, _ := bufio.NewReader(stdinReader).ReadString('\n')
		answer = strings.ToLower(strings.TrimSpace(answer))
		if answer != "y" && answer != "yes" {
			fmt.Fprintln(stderr, "provision-canonical: the confirmation was declined; no files were written")
			return 2
		}
	}

	materials, err := applyTenant(provisioner, bindings)
	if err != nil {
		fmt.Fprintf(stderr, "provision-canonical: %v\n", err)
		return 1
	}
	for _, material := range materials {
		fmt.Fprintf(stdout, "wrote %s\n", material.Path)
	}
	fmt.Fprintf(stdout, "Canonical provisioning: PASS (%d files written)\n", len(materials))
	return 0
}

// usage writes the canonical usage line.
func usage(stderr io.Writer) {
	fmt.Fprintf(stderr, "usage: provision-canonical [--repo <path>] [--home <path>] [--territory-home <path>] [--provenance-home <name>=<path>]... [--dry-run] [--yes] [--version]\n")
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
// provenance home, because the composition renders read the fragment bytes
// from that tree. The semantics mirror the verifier's own resolver exactly.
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

// writePlan writes the dry-run plan of the provisioning.
func writePlan(stdout io.Writer, materials []canonical.Materialization) {
	fmt.Fprintf(stdout, "Canonical provisioning plan: no files written (%d)\n", len(materials))
	for _, material := range materials {
		fmt.Fprintf(stdout, "would write %s (from %s)\n", material.Path, material.Source)
	}
}

// decodeTenantBindings reads and strictly decodes the tenant's binding
// manifest.
func decodeTenantBindings(root string, stderr io.Writer) (canonical.Bindings, int) {
	contents, err := readFile(filepath.Join(root, bindingsFileName))
	if err != nil {
		fmt.Fprintf(stderr, "provision-canonical: read %s: %v\n", bindingsFileName, err)
		return canonical.Bindings{}, 1
	}
	bindings, err := canonical.DecodeBindings(contents)
	if err != nil {
		fmt.Fprintf(stderr, "provision-canonical: %v\n", err)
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
// topics would otherwise claim writes no seam carries. The semantics mirror
// the verifier's resolveTerritoryRoot exactly.
func resolveTerritoryRoot(territory string, bindings canonical.Bindings) (string, error) {
	if territory != "" {
		return territory, nil
	}
	if bindings.Toolchain != nil {
		return "", fmt.Errorf("the binding manifest binds a toolchain section; pass --territory-home <path>")
	}
	return "", nil
}

// planTenantMaterials is the default planning seam.
func planTenantMaterials(provisioner canonical.Provisioner, bindings canonical.Bindings) ([]canonical.Materialization, error) {
	return provisioner.Plan(bindings)
}

// applyTenantMaterials is the default apply seam.
func applyTenantMaterials(provisioner canonical.Provisioner, bindings canonical.Bindings) ([]canonical.Materialization, error) {
	return provisioner.Apply(bindings)
}

// detectTerminal reports whether the standard input is an interactive
// terminal.
func detectTerminal() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
