package canonical

import (
	"fmt"
	"strings"
	"testing"
)

// testHomeRegistryJSON is the fixture provenance-home contract registry: the
// composition block binds the format contract, the areas block binds the
// fragment membership, and the exclusive area binds the package-manager
// coupling against the derived identity.
const testHomeRegistryJSON = `{
  "schemaVersion": 2,
  "composition": { "format": "gitignore", "fragmentRoot": "configs/vscodeignore/fragments", "fragmentSuffix": ".vscodeignore", "exclusiveArea": "package-manager" },
  "areas": {
    "core": { "title": "Universal packaging surfaces", "concerns": [] },
    "node": { "title": "Node ecosystem surfaces", "concerns": ["core"] },
    "package-manager": { "title": "Package manager contracts", "concerns": ["pnpm"] },
    "bundler": { "title": "Bundler contracts", "concerns": ["esbuild"] },
    "linting": { "title": "Linter contracts", "concerns": ["eslint"] }
  }
}`

// compositionFragmentsFixture is the binding fragment list the composition
// proofs run against: core, one node fragment, and the exclusively bound
// package-manager fragment matching the derived pnpm identity.
var compositionFragmentsFixture = []string{"core", "node/core", "package-manager/pnpm"}

func testHomeRegistryPin() RegistryPin {
	return RegistryPin{Path: "configs/vscodeignore/registry.json", SHA256: Sum256Hex([]byte(testHomeRegistryJSON))}
}

func TestValidateCompositionContract(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		contract := CompositionContract{Format: "gitignore", FragmentRoot: "configs/vscodeignore/fragments", FragmentSuffix: ".vscodeignore"}
		if err := validateCompositionContract(contract); err != nil {
			t.Fatalf("validateCompositionContract: %v", err)
		}
	})
	t.Run("unimplemented format fails closed", func(t *testing.T) {
		contract := CompositionContract{Format: "dockerfile", FragmentRoot: "configs/ignore", FragmentSuffix: ".ignore"}
		if err := validateCompositionContract(contract); err == nil || !strings.Contains(err.Error(), "no implemented renderer") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("traversal fragment root", func(t *testing.T) {
		contract := CompositionContract{Format: "gitignore", FragmentRoot: "../fragments", FragmentSuffix: ".vscodeignore"}
		if err := validateCompositionContract(contract); err == nil || !strings.Contains(err.Error(), "parent traversal") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("empty fragment suffix", func(t *testing.T) {
		contract := CompositionContract{Format: "gitignore", FragmentRoot: "configs/vscodeignore/fragments", FragmentSuffix: ""}
		if err := validateCompositionContract(contract); err == nil || !strings.Contains(err.Error(), "fragmentSuffix must not be empty") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("bad exclusive area form", func(t *testing.T) {
		contract := CompositionContract{Format: "gitignore", FragmentRoot: "configs/vscodeignore/fragments", FragmentSuffix: ".vscodeignore", ExclusiveArea: "Bad_Area"}
		if err := validateCompositionContract(contract); err == nil || !strings.Contains(err.Error(), "lowercase kebab area name") {
			t.Fatalf("err = %v", err)
		}
	})
}

func testCompositionTree() map[string][]byte {
	return map[string][]byte{
		"configs/vscodeignore/registry.json":                               []byte(testHomeRegistryJSON),
		"configs/vscodeignore/fragments/core.vscodeignore":                 []byte("node_modules/\n"),
		"configs/vscodeignore/fragments/node/core.vscodeignore":            []byte("src/\n"),
		"configs/vscodeignore/fragments/package-manager/pnpm.vscodeignore": []byte(".pnpm/\n"),
	}
}

// compositionContractFixture is the decoded fixture render contract.
func compositionContractFixture() CompositionContract {
	return CompositionContract{Format: "gitignore", FragmentRoot: "configs/vscodeignore/fragments", FragmentSuffix: ".vscodeignore", ExclusiveArea: "package-manager"}
}

// compositionRenderFixture renders the fixture composition at the fixture
// registry pin — the bytes every composition proof compares against.
func compositionRenderFixture(t *testing.T) []byte {
	t.Helper()
	pin := testHomeRegistryPin()
	rendered, err := RenderComposition(compositionReadSeam(testCompositionTree()), "vscodeignore", compositionContractFixture(), compositionFragmentsFixture, pin.SHA256)
	if err != nil {
		t.Fatalf("RenderComposition: %v", err)
	}
	return rendered
}

// compositionArtifactFixture is the passing composition binding over the
// fixture tree.
func compositionArtifactFixture(t *testing.T) ArtifactBinding {
	t.Helper()
	pin := testHomeRegistryPin()
	return ArtifactBinding{
		Family:       "vscodeignore",
		Path:         ".vscodeignore",
		SHA256:       Sum256Hex(compositionRenderFixture(t)),
		Home:         "vscode-extension-governance",
		HomeRegistry: &pin,
		Fragments:    append([]string{}, compositionFragmentsFixture...),
	}
}

func compositionReadSeam(tree map[string][]byte) func(path string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		contents, found := tree[path]
		if !found {
			return nil, fmt.Errorf("no such home file: %s", path)
		}
		return contents, nil
	}
}

func TestPinnedHomeRegistryProofs(t *testing.T) {
	tree := testCompositionTree()
	t.Run("valid instance", func(t *testing.T) {
		instance, err := pinnedHomeRegistry(compositionReadSeam(tree), testHomeRegistryPin())
		if err != nil {
			t.Fatalf("pinnedHomeRegistry: %v", err)
		}
		if instance.Composition == nil || instance.Composition.Format != "gitignore" {
			t.Fatalf("instance = %+v", instance)
		}
	})
	t.Run("read error", func(t *testing.T) {
		delete(tree, "configs/vscodeignore/registry.json")
		if _, err := pinnedHomeRegistry(compositionReadSeam(tree), testHomeRegistryPin()); err == nil || !strings.Contains(err.Error(), "read the pinned home registry") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("hash divergence", func(t *testing.T) {
		tree["configs/vscodeignore/registry.json"] = []byte(`{"schemaVersion":2}`)
		if _, err := pinnedHomeRegistry(compositionReadSeam(tree), testHomeRegistryPin()); err == nil || !strings.Contains(err.Error(), "the pinned home registry hash") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("invalid json", func(t *testing.T) {
		pin := testHomeRegistryPin()
		contents := []byte("not json")
		pin.SHA256 = Sum256Hex(contents)
		tree["configs/vscodeignore/registry.json"] = contents
		if _, err := pinnedHomeRegistry(compositionReadSeam(tree), pin); err == nil || !strings.Contains(err.Error(), "valid JSON") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("missing schema version", func(t *testing.T) {
		pin := testHomeRegistryPin()
		contents := []byte(`{"composition":{"format":"gitignore","fragmentRoot":"r","fragmentSuffix":".x"}}`)
		pin.SHA256 = Sum256Hex(contents)
		tree["configs/vscodeignore/registry.json"] = contents
		if _, err := pinnedHomeRegistry(compositionReadSeam(tree), pin); err == nil || !strings.Contains(err.Error(), "no schema version") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("missing composition block", func(t *testing.T) {
		pin := testHomeRegistryPin()
		contents := []byte(`{"schemaVersion":2}`)
		pin.SHA256 = Sum256Hex(contents)
		tree["configs/vscodeignore/registry.json"] = contents
		if _, err := pinnedHomeRegistry(compositionReadSeam(tree), pin); err == nil || !strings.Contains(err.Error(), "no composition block") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("invalid composition block", func(t *testing.T) {
		pin := testHomeRegistryPin()
		contents := []byte(`{"schemaVersion":2,"composition":{"format":"webpack","fragmentRoot":"r","fragmentSuffix":".x"}}`)
		pin.SHA256 = Sum256Hex(contents)
		tree["configs/vscodeignore/registry.json"] = contents
		if _, err := pinnedHomeRegistry(compositionReadSeam(tree), pin); err == nil || !strings.Contains(err.Error(), "composition block is invalid") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestRenderComposition(t *testing.T) {
	contract := CompositionContract{Format: "gitignore", FragmentRoot: "configs/vscodeignore/fragments", FragmentSuffix: ".vscodeignore"}
	read := compositionReadSeam(testCompositionTree())
	pin := strings.Repeat("f", 64)

	t.Run("renders the canonical header and seam headers in declared order", func(t *testing.T) {
		rendered, err := RenderComposition(read, "vscodeignore", contract, []string{"core", "node/core"}, pin)
		if err != nil {
			t.Fatalf("RenderComposition: %v", err)
		}
		want := "# canonical: vscodeignore core + node/core @ " + pin + " — governed region, do not edit\n" +
			"node_modules/\n\n# node/core\nsrc/\n"
		if string(rendered) != want {
			t.Fatalf("rendered = %q, want %q", string(rendered), want)
		}
	})
	t.Run("rejects a fragment list without the core first", func(t *testing.T) {
		if _, err := RenderComposition(read, "vscodeignore", contract, []string{"node/core", "core"}, pin); err == nil || !strings.Contains(err.Error(), "must begin with the core fragment") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("rejects an unreadable fragment with the exact path", func(t *testing.T) {
		if _, err := RenderComposition(read, "vscodeignore", contract, []string{"core", "bundler/esbuild"}, pin); err == nil || !strings.Contains(err.Error(), "read the fragment configs/vscodeignore/fragments/bundler/esbuild.vscodeignore") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("rejects a negation in any fragment", func(t *testing.T) {
		tree := testCompositionTree()
		tree["configs/vscodeignore/fragments/node/core.vscodeignore"] = []byte("!src/\n")
		if _, err := RenderComposition(compositionReadSeam(tree), "vscodeignore", contract, []string{"core", "node/core"}, pin); err == nil || !strings.Contains(err.Error(), "carries the negation") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("rejects a pattern restatement across fragments", func(t *testing.T) {
		tree := testCompositionTree()
		tree["configs/vscodeignore/fragments/node/core.vscodeignore"] = []byte("node_modules/\n")
		if _, err := RenderComposition(compositionReadSeam(tree), "vscodeignore", contract, []string{"core", "node/core"}, pin); err == nil || !strings.Contains(err.Error(), "restates the pattern") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestCompositionFragmentInLibrary(t *testing.T) {
	registry, err := pinnedHomeRegistry(compositionReadSeam(testCompositionTree()), testHomeRegistryPin())
	if err != nil {
		t.Fatalf("pinnedHomeRegistry: %v", err)
	}
	if err := compositionFragmentInLibrary(registry.Areas, "core"); err != nil {
		t.Fatalf("core must exist: %v", err)
	}
	if err := compositionFragmentInLibrary(registry.Areas, "node/core"); err != nil {
		t.Fatalf("node/core must exist: %v", err)
	}
	if err := compositionFragmentInLibrary(registry.Areas, "node/vscode"); err == nil || !strings.Contains(err.Error(), "carries no fragment") {
		t.Fatalf("err = %v", err)
	}
	if err := compositionFragmentInLibrary(registry.Areas, "testing/vitest"); err == nil || !strings.Contains(err.Error(), "carries no area") {
		t.Fatalf("err = %v", err)
	}
}

func TestCompositionCoverageViolations(t *testing.T) {
	t.Run("clean region passes", func(t *testing.T) {
		region := []byte("# canonical: vscodeignore core @ pin — governed region, do not edit\nnode_modules/\nsrc/\n")
		if violations := CompositionCoverageViolations(region); len(violations) != 0 {
			t.Fatalf("violations = %v", violations)
		}
	})
	t.Run("excluded required surface is reported", func(t *testing.T) {
		region := []byte("package.json\nREADME.md\n")
		violations := CompositionCoverageViolations(region)
		if len(violations) == 0 || violations[0] != "package.json" {
			t.Fatalf("violations = %v", violations)
		}
	})
	t.Run("license family stays protected", func(t *testing.T) {
		region := []byte("LICENSE\nLICENSES/**\n")
		if violations := CompositionCoverageViolations(region); !containsViolation(violations, "LICENSE") {
			t.Fatalf("violations = %v", violations)
		}
	})
}

func containsViolation(violations []string, name string) bool {
	for _, violation := range violations {
		if violation == name {
			return true
		}
	}
	return false
}

func TestCompositionRenderMotorBranches(t *testing.T) {
	t.Run("an exclusive area without any bound fragment fails closed", func(t *testing.T) {
		artifact := ArtifactBinding{
			Family:       "vscodeignore",
			Path:         ".vscodeignore",
			Home:         "vscode-extension-governance",
			HomeRegistry: nil,
			Fragments:    []string{"core", "node/core"},
		}
		if _, err := compositionRender(compositionReadSeam(testCompositionTree()), artifact, PackageIdentity{Name: "pnpm"}); err == nil || !strings.Contains(err.Error(), "carries no pinned home registry") {
			t.Fatalf("err = %v", err)
		}
		artifact.HomeRegistry = &RegistryPin{Path: "configs/vscodeignore/registry.json", SHA256: Sum256Hex([]byte(testHomeRegistryJSON))}
		if _, err := compositionRender(compositionReadSeam(testCompositionTree()), artifact, PackageIdentity{Name: "pnpm"}); err == nil || !strings.Contains(err.Error(), "want exactly one") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a library without the core area fails closed", func(t *testing.T) {
		registry := strings.Replace(testHomeRegistryJSON, `    "core": { "title": "Universal packaging surfaces", "concerns": [] },`, "", 1)
		tree := testCompositionTree()
		tree["configs/vscodeignore/registry.json"] = []byte(registry)
		pin := testHomeRegistryPin()
		pin.SHA256 = Sum256Hex([]byte(registry))
		artifact := ArtifactBinding{Family: "vscodeignore", Path: ".vscodeignore", Home: "vscode-extension-governance", HomeRegistry: &pin, Fragments: []string{"core"}}
		if _, err := compositionRender(compositionReadSeam(tree), artifact, PackageIdentity{Name: "pnpm"}); err == nil || !strings.Contains(err.Error(), "carries no fragment \"core\"") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a composition excluding a required surface fails closed", func(t *testing.T) {
		registry := `{"schemaVersion":2,"composition":{"format":"gitignore","fragmentRoot":"configs/vscodeignore/fragments","fragmentSuffix":".vscodeignore"},"areas":{"core":{"title":"Universal packaging surfaces","concerns":[]}}}`
		tree := testCompositionTree()
		tree["configs/vscodeignore/registry.json"] = []byte(registry)
		tree["configs/vscodeignore/fragments/core.vscodeignore"] = []byte("package.json\n")
		pin := testHomeRegistryPin()
		pin.SHA256 = Sum256Hex([]byte(registry))
		artifact := ArtifactBinding{Family: "vscodeignore", Path: ".vscodeignore", Home: "vscode-extension-governance", HomeRegistry: &pin, Fragments: []string{"core"}}
		if _, err := compositionRender(compositionReadSeam(tree), artifact, PackageIdentity{Name: "pnpm"}); err == nil || !strings.Contains(err.Error(), "excludes the required surfaces: package.json") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("a member fragment the tree cannot deliver fails closed", func(t *testing.T) {
		registry := `{"schemaVersion":2,"composition":{"format":"gitignore","fragmentRoot":"configs/vscodeignore/fragments","fragmentSuffix":".vscodeignore"},"areas":{"core":{"title":"Universal packaging surfaces","concerns":[]}}}`
		tree := testCompositionTree()
		tree["configs/vscodeignore/registry.json"] = []byte(registry)
		delete(tree, "configs/vscodeignore/fragments/core.vscodeignore")
		pin := testHomeRegistryPin()
		pin.SHA256 = Sum256Hex([]byte(registry))
		artifact := ArtifactBinding{Family: "vscodeignore", Path: ".vscodeignore", Home: "vscode-extension-governance", HomeRegistry: &pin, Fragments: []string{"core"}}
		if _, err := compositionRender(compositionReadSeam(tree), artifact, PackageIdentity{Name: "pnpm"}); err == nil || !strings.Contains(err.Error(), "read the fragment configs/vscodeignore/fragments/core.vscodeignore") {
			t.Fatalf("err = %v", err)
		}
	})
}
