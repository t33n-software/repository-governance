package canonical

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

// compositionFormats is the closed set of composition render formats the
// fleet interpreter implements. The format is an algorithm-class token,
// never an ecosystem name: a new ignore home binds the existing format and
// contributes its fragment data, and only a genuinely new render algorithm
// extends this set.
var compositionFormats = map[string]struct{}{
	"gitignore": {},
}

// CompositionContract is the home-owned render contract decoded from the
// composition block of a provenance home's registry instance: the format
// class, the fragment root, the fragment suffix completing each path as
// <fragmentRoot>/<id><fragmentSuffix>, and the optional exclusively-bound
// area whose single composed fragment is proven against a derived identity.
// Header form, ordering law, negation law, and the overlap guard are fleet
// format laws and never fields here.
type CompositionContract struct {
	Format         string `json:"format"`
	FragmentRoot   string `json:"fragmentRoot"`
	FragmentSuffix string `json:"fragmentSuffix"`
	ExclusiveArea  string `json:"exclusiveArea"`
}

// homeArea is one area entry of the provenance home's membership catalog.
type homeArea struct {
	Title    string   `json:"title"`
	Concerns []string `json:"concerns"`
}

// homeRegistryInstance is the decoded wire form of a provenance home's
// pinned contract registry: the render contract plus the fragment
// membership the composition binds against. The decode tolerates additive
// home-owned fields; the verifier proves the blocks it consumes with.
type homeRegistryInstance struct {
	SchemaVersion int                  `json:"schemaVersion"`
	Composition   *CompositionContract `json:"composition"`
	Areas         map[string]homeArea  `json:"areas"`
}

// validateCompositionContract binds the closed grammar of the home-side
// render contract: an implemented format, a repository-relative fragment
// root, and a suffix opening the composition grammar. An unimplemented
// format is a fail-closed error, never a silent fallback.
func validateCompositionContract(contract CompositionContract) error {
	if _, implemented := compositionFormats[contract.Format]; !implemented {
		return fmt.Errorf("composition.format %q has no implemented renderer", contract.Format)
	}
	if err := validateManifestPath("composition.fragmentRoot", contract.FragmentRoot); err != nil {
		return err
	}
	if contract.FragmentSuffix == "" {
		return fmt.Errorf("composition.fragmentSuffix must not be empty")
	}
	if contract.ExclusiveArea != "" && !kebabNamePattern.MatchString(contract.ExclusiveArea) {
		return fmt.Errorf("composition.exclusiveArea must be a lowercase kebab area name: %q", contract.ExclusiveArea)
	}
	return nil
}

// pinnedHomeRegistry reads and proves the pinned contract registry of a
// provenance home through the provided read seam: the file's content hash
// must equal the bound hash and the decode must carry a schema version and
// a valid composition block. The verifier and the provisioner share this
// proof so the pinned-registry semantics exist exactly once.
func pinnedHomeRegistry(read func(path string) ([]byte, error), pin RegistryPin) (homeRegistryInstance, error) {
	var instance homeRegistryInstance
	contents, err := read(pin.Path)
	if err != nil {
		return instance, fmt.Errorf("read the pinned home registry %s: %w", pin.Path, err)
	}
	if hash := Sum256Hex(contents); hash != pin.SHA256 {
		return instance, fmt.Errorf("the pinned home registry hash %s diverges from the bound hash %s", hash, pin.SHA256)
	}
	if err := json.Unmarshal(contents, &instance); err != nil {
		return instance, fmt.Errorf("the pinned home registry must contain valid JSON: %w", err)
	}
	if instance.SchemaVersion < 1 {
		return instance, fmt.Errorf("the pinned home registry carries no schema version")
	}
	if instance.Composition == nil {
		return instance, fmt.Errorf("the pinned home registry carries no composition block")
	}
	if err := validateCompositionContract(*instance.Composition); err != nil {
		return instance, fmt.Errorf("the pinned home registry composition block is invalid: %w", err)
	}
	return instance, nil
}

// RenderComposition renders the composition of one artifact family from the
// provenance home's fragment tree: the canonical header naming the family,
// the bound fragment list, and the home pin, then every fragment in the
// declared order with its seam header. The render is fail-closed: an
// invalid fragment list, an unreadable fragment, a pattern restatement
// inside one composition, or a negation in any fragment is an error, never
// a weakened output. The gitignore-family negation law is stricter here
// than on the version-control surface: the packaging ignore file carries
// no negation rules anywhere.
func RenderComposition(readHome func(path string) ([]byte, error), family string, contract CompositionContract, fragments []string, homeSHA string) ([]byte, error) {
	if err := ValidateCanonicalFragments(fragments); err != nil {
		return nil, fmt.Errorf("the fragment list %s", err)
	}
	var region strings.Builder
	region.WriteString("# canonical: " + family + " " + strings.Join(fragments, " + ") + " @ " + homeSHA + " — governed region, do not edit\n")
	seenPatterns := make(map[string]string)
	for index, fragment := range fragments {
		path := contract.FragmentRoot + "/" + fragment + contract.FragmentSuffix
		raw, err := readHome(path)
		if err != nil {
			return nil, fmt.Errorf("read the fragment %s: %w", path, err)
		}
		content := string(raw)
		patterns := gitignorePatternLines(content)
		for _, pattern := range patterns {
			normalized := strings.TrimSpace(pattern)
			if strings.HasPrefix(normalized, "!") {
				return nil, fmt.Errorf("the fragment %s carries the negation %q, which the packaging ignore surface forbids", fragment, normalized)
			}
			if owner, found := seenPatterns[normalized]; found {
				return nil, fmt.Errorf("the fragment %s restates the pattern %q of %s", fragment, normalized, owner)
			}
			seenPatterns[normalized] = fragment
		}
		if index == 0 {
			region.WriteString(strings.TrimRight(content, "\n"))
			continue
		}
		region.WriteString("\n\n# " + fragment + "\n")
		region.WriteString(strings.TrimRight(content, "\n"))
	}
	region.WriteString("\n")
	return []byte(region.String()), nil
}

// compositionFragmentInLibrary proves one bound fragment identifier against
// the provenance home's membership catalog: the core fragment is the root
// area, every other name resolves through its area's concern list. A bound
// identifier the library does not publish is a fail-closed error.
func compositionFragmentInLibrary(areas map[string]homeArea, fragment string) error {
	if fragment == "core" {
		if _, found := areas["core"]; !found {
			return fmt.Errorf("the home registry carries no fragment %q", fragment)
		}
		return nil
	}
	area, concern, _ := strings.Cut(fragment, "/")
	entry, found := areas[area]
	if !found {
		return fmt.Errorf("the home registry carries no area %q", area)
	}
	for _, published := range entry.Concerns {
		if published == concern {
			return nil
		}
	}
	return fmt.Errorf("the home registry carries no fragment %q in the area %q", fragment, area)
}

// compositionRequiredProbes are the surfaces a rendered packaging ignore
// file must never exclude: the runtime manifest, the marketplace pair, the
// protected license family, and the bundled entry point. The probe covers
// the bundle format of the organization-wide build engine; a tenant whose
// entry deviates carries the deviation through its own composition — the
// probe is the minimum floor, not the complete contract.
var compositionRequiredProbes = []struct {
	path  []string
	isDir bool
	name  string
}{
	{path: []string{"package.json"}, name: "package.json"},
	{path: []string{"README.md"}, name: "README.md"},
	{path: []string{"CHANGELOG.md"}, name: "CHANGELOG.md"},
	{path: []string{"LICENSE"}, name: "LICENSE"},
	{path: []string{"LICENSES"}, isDir: true, name: "LICENSES/"},
	{path: []string{"LICENSES", "placeholder"}, name: "LICENSES/<content>"},
	{path: []string{"dist", "extension.mjs"}, name: "dist/extension.mjs"},
}

// CompositionCoverageViolations evaluates one rendered composition against
// the required-content probes with the Git-compatible pattern semantics of
// the bound engine and returns the excluded required surfaces; an empty
// result is the only pass.
func CompositionCoverageViolations(content []byte) []string {
	patterns := make([]gitignore.Pattern, 0)
	for _, line := range gitignorePatternLines(string(content)) {
		patterns = append(patterns, gitignore.ParsePattern(line, nil))
	}
	matcher := gitignore.NewMatcher(patterns)
	violations := make([]string, 0)
	for _, probe := range compositionRequiredProbes {
		if matcher.Match(probe.path, probe.isDir) {
			violations = append(violations, probe.name)
		}
	}
	return violations
}

// compositionRender is the shared proof motor of every composition binding:
// it loads the pinned contract registry of the provenance home, proves each
// bound fragment against the home's membership catalog, proves the
// exclusive-area coupling against the derived package-manager identity,
// renders the governed file through the fleet format laws, and refuses a
// render that excludes a required surface. Verifier and provisioner consume
// the same function, so the composition semantics exist exactly once.
func compositionRender(readHome func(path string) ([]byte, error), artifact ArtifactBinding, identity PackageIdentity) ([]byte, error) {
	if artifact.HomeRegistry == nil {
		return nil, fmt.Errorf("the composition binding of the family %q carries no pinned home registry", artifact.Family)
	}
	instance, err := pinnedHomeRegistry(readHome, *artifact.HomeRegistry)
	if err != nil {
		return nil, err
	}
	for _, fragment := range artifact.Fragments {
		if err := compositionFragmentInLibrary(instance.Areas, fragment); err != nil {
			return nil, fmt.Errorf("the composition of the family %s %s", artifact.Family, err)
		}
	}
	contract := instance.Composition
	if contract.ExclusiveArea != "" {
		boundName, boundCount := "", 0
		for _, fragment := range artifact.Fragments {
			area, concern, _ := strings.Cut(fragment, "/")
			if area == contract.ExclusiveArea {
				boundCount++
				boundName = concern
			}
		}
		if boundCount != 1 {
			return nil, fmt.Errorf("the composition of the family %s binds %d fragments of the exclusive area %q, want exactly one", artifact.Family, boundCount, contract.ExclusiveArea)
		}
		if boundName != identity.Name {
			return nil, fmt.Errorf("the composition of the family %s binds the %q fragment of the exclusive area %q, but the derived identity is %q", artifact.Family, boundName, contract.ExclusiveArea, identity.Name)
		}
	}
	rendered, err := RenderComposition(readHome, artifact.Family, *contract, artifact.Fragments, artifact.HomeRegistry.SHA256)
	if err != nil {
		return nil, err
	}
	if violations := CompositionCoverageViolations(rendered); len(violations) > 0 {
		return nil, fmt.Errorf("the rendered composition of the family %s excludes the required surfaces: %s", artifact.Family, strings.Join(violations, ", "))
	}
	return rendered, nil
}
