package canonical

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"reflect"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

// territoryConfigRoot is the territory-relative root of the config family
// tree.
const territoryConfigRoot = "configs"

// deliveryLaneLeafPath is the tenant-relative path of the delivery-lane leaf
// whose invariants the single-project lanes guard.
const deliveryLaneLeafPath = "tsconfig.node.json"

// categoryProofContract is the proof map of one registry entry.
type categoryProofContract struct {
	BaseByteIdentity bool     `json:"baseByteIdentity"`
	LeafInvariants   []string `json:"leafInvariants"`
	BehaviorGate     []string `json:"behaviorGate"`
}

// categoryRegistryEntry is one category of the pinned territory registry.
type categoryRegistryEntry struct {
	ID        string                `json:"id"`
	Title     string                `json:"title"`
	Artifacts map[string]string     `json:"artifacts"`
	Proof     categoryProofContract `json:"proof"`
}

// categoryRegistryInstance is the decoded wire form of the pinned territory
// registry instance. The instance is hash-pinned by the binding; the decode
// carries the fields the verifier proves with and tolerates additive
// territory-owned fields. Derivation is the territory's declaration of how
// the fleet derives the package-manager identity and the conditional
// workspace document from the ecosystem package contract: the fleet carries
// the readers, the territory carries the facts, the binding manifest carries
// the selection.
type categoryRegistryInstance struct {
	SchemaVersion int                     `json:"schemaVersion"`
	Derivation    *DerivationContract     `json:"derivation"`
	Categories    []categoryRegistryEntry `json:"categories"`
}

// tsconfigDocument carries the two surfaces of a tsconfig leaf the verifier
// guards: the compiler options and the top-level include list.
type tsconfigDocument struct {
	CompilerOptions map[string]any
	Include         []string
}

// categoryTerritoryDir derives the territory directory of a category's
// artifacts for one family: configs/<family>/<category-id>/ — the
// declaration, the folder, and the artifacts are provably the same path
// without a mapping table.
func categoryTerritoryDir(family, category string) string {
	return territoryConfigRoot + "/" + family + "/" + category + "/"
}

// categoryRegistryLookup resolves the declared category's registry entry; a
// nil result declares an unregistered category.
func categoryRegistryLookup(instance categoryRegistryInstance, category string) *categoryRegistryEntry {
	for index := range instance.Categories {
		if instance.Categories[index].ID == category {
			return &instance.Categories[index]
		}
	}
	return nil
}

// verifyToolchainConfig runs the category binding's fail-closed proofs — the
// levels one to four of the registry's verification contract. The fifth
// level stays the tenant's toolchain behavior gate and is never substituted
// by this proof. A tenant without a toolchain binding and without a declared
// category skips every config-topic proof; a declaration on exactly one
// surface is a finding, never a silent state.
func (v Verifier) verifyToolchainConfig(bindings Bindings, seam qualityConfigDocument) []Finding {
	toolchain := bindings.Toolchain
	seamCategory := seam.Toolchain.Category
	check := "toolchain config"
	if toolchain == nil {
		if seamCategory != "" {
			return []Finding{mismatchFinding(check,
				fmt.Sprintf("the config seam declares the category %q, but the binding manifest carries no toolchain section", seamCategory))}
		}
		return nil
	}
	if seamCategory == "" {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the binding manifest declares the category %q, but the config seam declares none", toolchain.Category))}
	}
	if seamCategory != toolchain.Category {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the config seam declares the category %q, but the binding manifest binds %q", seamCategory, toolchain.Category))}
	}
	if seam.Toolchain.Language != "node-typescript" {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the toolchain section binds the node-typescript territory's config families, but the config seam declares the language %q", seam.Toolchain.Language))}
	}

	instance, err := pinnedCategoryRegistry(v.ReadTerritory, toolchain.Registry)
	if err != nil {
		return []Finding{mismatchFinding(check, err.Error())}
	}
	if instance.Derivation == nil {
		return []Finding{mismatchFinding(check,
			"the pinned registry carries no derivation block; the package-manager identity has no declared owner surface")}
	}
	entry := categoryRegistryLookup(instance, toolchain.Category)
	if entry == nil {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the pinned registry carries no entry for the declared category %q", toolchain.Category))}
	}

	identity, workspacePath, identityFindings := v.derivePackageIdentity(check, instance.Derivation)
	findings := make([]Finding, 0)
	findings = append(findings, v.verifyConfigArtifacts(check, *entry, toolchain.Category, toolchain.Artifacts, identity)...)
	findings = append(findings, v.verifyConfigDeliveryLane(check, toolchain)...)
	findings = append(findings, identityFindings...)
	if len(identityFindings) > 0 {
		return findings
	}
	if workspacePath != "" {
		findings = append(findings, v.verifyWorkspacePolicy(check, workspacePath, instance.Derivation)...)
	}
	return findings
}

// derivePackageIdentity reads the ecosystem package contract declared by the
// territory's derivation block and derives the package-manager identity the
// composition proofs couple against; the conditional workspace document path
// follows from the same derivation. The derivation is fail-closed: a missing
// contract document, a missing identity declaration, or a malformed
// declaration is a finding, never a silent state. The binding manifest
// carries no package-manager field to fall back on, so the ecosystem
// contract is the only truth source by construction. An empty path declares
// that the derived tool carries no workspace document and the policy proof
// is skipped.
func (v Verifier) derivePackageIdentity(check string, derivation *DerivationContract) (PackageIdentity, string, []Finding) {
	contents, err := v.ReadTenant(derivation.ContractFile)
	if err != nil {
		return PackageIdentity{}, "", []Finding{readErrorFinding(check, derivation.ContractFile, err)}
	}
	identity, err := derivePackageManager(contents, *derivation)
	if err != nil {
		return PackageIdentity{}, "", []Finding{mismatchFinding(check, err.Error())}
	}
	return identity, workspaceDocumentPath(identity, derivation.WorkspaceFiles), nil
}

// pinnedCategoryRegistry reads and proves the pinned registry instance
// through the provided territory read seam: the territory file's content
// hash must equal the bound hash, and the decode must carry a schema version
// and at least one category. The verifier and the provisioner share this
// proof so the pinned-registry semantics exist exactly once.
func pinnedCategoryRegistry(read func(path string) ([]byte, error), pin RegistryPin) (categoryRegistryInstance, error) {
	var instance categoryRegistryInstance
	contents, err := read(pin.Path)
	if err != nil {
		return instance, fmt.Errorf("read the pinned registry %s: %w", pin.Path, err)
	}
	if hash := Sum256Hex(contents); hash != pin.SHA256 {
		return instance, fmt.Errorf("the pinned registry hash %s diverges from the bound hash %s", hash, pin.SHA256)
	}
	if err := json.Unmarshal(contents, &instance); err != nil {
		return instance, fmt.Errorf("the pinned registry must contain valid JSON: %w", err)
	}
	if instance.SchemaVersion < 1 {
		return instance, fmt.Errorf("the pinned registry carries no schema version")
	}
	if len(instance.Categories) == 0 {
		return instance, fmt.Errorf("the pinned registry carries no categories")
	}
	if instance.Derivation != nil {
		if err := validateDerivation(*instance.Derivation); err != nil {
			return instance, fmt.Errorf("the pinned registry derivation block is invalid: %w", err)
		}
	}
	return instance, nil
}

// verifyConfigArtifacts proves the bound artifacts: a byte-identity binding
// (level two) compares the territory form and the tenant form against the
// declared hash, and the registry's artifact mapping must equal the derived
// category folder — the declaration, the folder, and the artifacts are one
// path. A binding with a fragment list is a composition: it renders through
// the shared proof motor against the provenance home's pinned contract
// registry and proves the tenant file byte-exact.
func (v Verifier) verifyConfigArtifacts(check string, entry categoryRegistryEntry, category string, artifacts []ArtifactBinding, identity PackageIdentity) []Finding {
	findings := make([]Finding, 0)
	for _, artifact := range artifacts {
		if len(artifact.Fragments) > 0 {
			findings = append(findings, v.verifyCompositionArtifact(check, artifact, identity)...)
			continue
		}
		dir, mapped := entry.Artifacts[artifact.Family]
		if !mapped {
			findings = append(findings, mismatchFinding(check,
				fmt.Sprintf("the pinned registry entry carries no artifact mapping for the family %q", artifact.Family)))
			continue
		}
		if derived := categoryTerritoryDir(artifact.Family, category); dir != derived {
			findings = append(findings, mismatchFinding(check,
				fmt.Sprintf("the registry maps the family %q to %q, but the category identity derives %q", artifact.Family, dir, derived)))
			continue
		}
		territoryPath := dir + path.Base(artifact.Path)
		territoryContents, err := v.ReadTerritory(territoryPath)
		if err != nil {
			findings = append(findings, readErrorFinding(check, territoryPath, err))
			continue
		}
		if hash := Sum256Hex(territoryContents); hash != artifact.SHA256 {
			findings = append(findings, mismatchFinding(check,
				fmt.Sprintf("the territory artifact %s hash %s diverges from the bound hash %s", territoryPath, hash, artifact.SHA256)))
			continue
		}
		tenantContents, err := v.ReadTenant(artifact.Path)
		if err != nil {
			findings = append(findings, readErrorFinding(check, artifact.Path, err))
			continue
		}
		if hash := Sum256Hex(tenantContents); hash != artifact.SHA256 {
			findings = append(findings, mismatchFinding(check,
				fmt.Sprintf("the tenant %s hash %s diverges from the bound hash %s", artifact.Path, hash, artifact.SHA256)))
		}
	}
	return findings
}

// verifyCompositionArtifact runs the composition proofs of one binding: the
// pinned contract registry of the provenance home, the membership and
// exclusive-area proofs, the rendered governed file, and the byte identity
// of tenant and render against the bound hash. A missing provenance seam is
// a fail-closed finding, never a skipped proof.
func (v Verifier) verifyCompositionArtifact(check string, artifact ArtifactBinding, identity PackageIdentity) []Finding {
	if v.ReadProvenance == nil {
		return []Finding{mismatchFinding(check, "the verifier carries no provenance-home read seam for the composition binding")}
	}
	read := func(path string) ([]byte, error) { return v.ReadProvenance(artifact.Home, path) }
	rendered, err := compositionRender(read, artifact, identity)
	if err != nil {
		return []Finding{mismatchFinding(check, err.Error())}
	}
	if hash := Sum256Hex(rendered); hash != artifact.SHA256 {
		return []Finding{mismatchFinding(check, fmt.Sprintf("the rendered composition %s hashes %s, not the bound %s", artifact.Path, hash, artifact.SHA256))}
	}
	tenantContents, err := v.ReadTenant(artifact.Path)
	if err != nil {
		return []Finding{readErrorFinding(check, artifact.Path, err)}
	}
	if !bytes.Equal(tenantContents, rendered) {
		return []Finding{mismatchFinding(check, fmt.Sprintf("the tenant %s is not the byte-exact composition of the bound fragments", artifact.Path))}
	}
	return nil
}

// verifyConfigDeliveryLane proves the delivery-lane leaf's lane invariants
// (level three) and the declared source roots (level four). The guard set is
// implemented per category lane; a lane without an implemented guard set is
// a fail-closed finding, never a skipped proof.
func (v Verifier) verifyConfigDeliveryLane(check string, toolchain *ToolchainBindings) []Finding {
	contents, err := v.ReadTenant(deliveryLaneLeafPath)
	if err != nil {
		return []Finding{readErrorFinding(check, deliveryLaneLeafPath, err)}
	}
	document, err := parseTSConfigDocument(contents)
	if err != nil {
		return []Finding{mismatchFinding(check, err.Error())}
	}
	findings := make([]Finding, 0)
	switch toolchain.Category {
	case "single-project/bundler-owned":
		findings = append(findings, guardCompilerOption(check, document.CompilerOptions, deliveryLaneLeafPath, "noEmit", true)...)
	case "single-project/direct-node":
		findings = append(findings, guardCompilerOption(check, document.CompilerOptions, deliveryLaneLeafPath, "module", "Node20")...)
		findings = append(findings, guardCompilerOption(check, document.CompilerOptions, deliveryLaneLeafPath, "moduleResolution", "Node16")...)
		findings = append(findings, guardCompilerOption(check, document.CompilerOptions, deliveryLaneLeafPath, "noEmit", false)...)
	case "single-project/direct-node/no-prebuild":
		findings = append(findings, guardCompilerOption(check, document.CompilerOptions, deliveryLaneLeafPath, "module", "Node20")...)
		findings = append(findings, guardCompilerOption(check, document.CompilerOptions, deliveryLaneLeafPath, "moduleResolution", "Node16")...)
	default:
		findings = append(findings, mismatchFinding(check,
			fmt.Sprintf("the verifier carries no implemented leaf-guard set for the category %q", toolchain.Category)))
		return findings
	}
	findings = append(findings, verifyConfigSourceRoots(check, document, toolchain.SourceRoots)...)
	return findings
}

// guardCompilerOption proves one invariant guard on the delivery lane's
// compiler options: the property must exist and carry exactly the guarded
// value.
func guardCompilerOption(check string, options map[string]any, leafPath, property string, guarded any) []Finding {
	value, found := options[property]
	if !found {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the delivery lane %s carries no %s property for its lane invariant", leafPath, property))}
	}
	if !reflect.DeepEqual(value, guarded) {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the delivery lane %s carries %s = %v, but the lane invariant guards %v", leafPath, property, value, guarded))}
	}
	return nil
}

// verifyConfigSourceRoots proves the declared source roots (level four):
// every declared root must be covered by at least one include entry of the
// delivery lane leaf.
func verifyConfigSourceRoots(check string, document tsconfigDocument, sourceRoots []string) []Finding {
	findings := make([]Finding, 0)
	for _, root := range sourceRoots {
		covered := false
		for _, entry := range document.Include {
			if includeCoversRoot(entry, root) {
				covered = true
				break
			}
		}
		if !covered {
			findings = append(findings, mismatchFinding(check,
				fmt.Sprintf("the declared source root %q is covered by no include entry of the delivery lane", root)))
		}
	}
	return findings
}

// includeCoversRoot decides whether one include entry covers a declared
// source root: the entry, with a leading ./ stripped, must equal the root or
// extend it below the same segment.
func includeCoversRoot(entry, root string) bool {
	normalized := strings.TrimPrefix(entry, "./")
	if normalized == root {
		return true
	}
	return strings.HasPrefix(normalized, root+"/")
}

// verifyWorkspacePolicy proves the workspace document's policy invariants
// (class four with class-three elements): every governed key of the
// territory's fortress baseline must carry the exact baseline value in the
// tenant document, while the territory-declared tenant-owned keys must exist
// with content that stays the tenant's own approved set. The document path,
// the baseline path, and the tenant-owned key list all come from the pinned
// registry's derivation block — never from the binding manifest and never
// from a fleet-side constant.
func (v Verifier) verifyWorkspacePolicy(check string, workspacePath string, derivation *DerivationContract) []Finding {
	tenantContents, err := v.ReadTenant(workspacePath)
	if err != nil {
		return []Finding{readErrorFinding(check, workspacePath, err)}
	}
	var tenant map[string]any
	if err := yaml.Unmarshal(tenantContents, &tenant); err != nil {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the tenant %s must be a valid YAML mapping: %v", workspacePath, err))}
	}
	baselinePath := derivation.BaselineFile
	baselineContents, err := v.ReadTerritory(baselinePath)
	if err != nil {
		return []Finding{readErrorFinding(check, baselinePath, err)}
	}
	var baseline map[string]any
	if err := yaml.Unmarshal(baselineContents, &baseline); err != nil {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the territory baseline %s must be a valid YAML mapping: %v", baselinePath, err))}
	}
	tenantOwned := make(map[string]struct{}, len(derivation.TenantOwnedKeys))
	for _, key := range derivation.TenantOwnedKeys {
		tenantOwned[key] = struct{}{}
	}
	findings := make([]Finding, 0)
	for _, key := range sortedYAMLKeys(baseline) {
		guarded := baseline[key]
		value, found := tenant[key]
		if !found {
			findings = append(findings, mismatchFinding(check,
				fmt.Sprintf("the tenant %s misses the governed key %q", workspacePath, key)))
			continue
		}
		if _, owned := tenantOwned[key]; owned {
			continue
		}
		if !reflect.DeepEqual(value, guarded) {
			findings = append(findings, mismatchFinding(check,
				fmt.Sprintf("the tenant %s carries %s = %v, but the fortress baseline binds %v", workspacePath, key, value, guarded)))
		}
	}
	return findings
}

// sortedYAMLKeys returns the mapping keys in sorted order so the findings
// stay deterministic across runs.
func sortedYAMLKeys(mapping map[string]any) []string {
	keys := make([]string, 0, len(mapping))
	for key := range mapping {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// parseTSConfigDocument extracts the guarded surfaces of a tsconfig
// document. TypeScript configuration files carry comments; the extraction
// strips comment forms outside string literals before the JSON decode.
func parseTSConfigDocument(contents []byte) (tsconfigDocument, error) {
	stripped, err := stripJSONComments(contents)
	if err != nil {
		return tsconfigDocument{}, err
	}
	var document struct {
		CompilerOptions map[string]any `json:"compilerOptions"`
		Include         []string       `json:"include"`
	}
	if err := json.Unmarshal([]byte(stripped), &document); err != nil {
		return tsconfigDocument{}, fmt.Errorf("the tsconfig document must carry valid JSON with comments: %w", err)
	}
	return tsconfigDocument{CompilerOptions: document.CompilerOptions, Include: document.Include}, nil
}

// stripJSONComments removes // line comments and /* block comments from a
// JSON-with-comments document without touching comment-like forms inside
// string literals.
func stripJSONComments(contents []byte) (string, error) {
	var out strings.Builder
	inString := false
	escaped := false
	for index := 0; index < len(contents); index++ {
		char := contents[index]
		if inString {
			out.WriteByte(char)
			if escaped {
				escaped = false
			} else if char == '\\' {
				escaped = true
			} else if char == '"' {
				inString = false
			}
			continue
		}
		switch char {
		case '"':
			inString = true
			out.WriteByte(char)
		case '/':
			if index+1 < len(contents) && contents[index+1] == '/' {
				for index+1 < len(contents) && contents[index+1] != '\n' {
					index++
				}
			} else if index+1 < len(contents) && contents[index+1] == '*' {
				end := bytes.Index(contents[index+2:], []byte("*/"))
				if end < 0 {
					return "", fmt.Errorf("the document carries an unterminated block comment")
				}
				index = index + 2 + end + 1
			} else {
				out.WriteByte(char)
			}
		default:
			out.WriteByte(char)
		}
	}
	if inString {
		return "", fmt.Errorf("the document carries an unterminated string")
	}
	return out.String(), nil
}
