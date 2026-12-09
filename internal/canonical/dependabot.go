package canonical

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// dependabotTreeRoot is the home-relative root of the dependabot fragment tree.
const dependabotTreeRoot = "hosting-platforms/github/files/dependabot"

// dependabotFragmentSuffix is the file suffix of every dependabot fragment: the
// fragments are blocks of one physical tenant document, never standalone
// configuration files.
const dependabotFragmentSuffix = ".dependabot.yml"

// dependabotHeaderFormat names the source fragments and the home pin inside the
// generated header of the governed file. The dependabot surface carries no free
// project block: the governed file is complete, so the recorded hash proves the
// full bytes and the verifier demands byte equality, not a prefix match.
const dependabotHeaderFormat = "# canonical: dependabot %s @ %s — governed file, do not edit\n"

const (
	// dependabotPolicyTargetBranch, dependabotPolicyInterval and
	// dependabotPolicyLimit are the fleet policy values every governed update
	// entry carries. They are data of the core fragment's contract, never a
	// tenant choice: a fragment that deviates is a home defect and fails closed.
	dependabotPolicyTargetBranch = "develop"
	dependabotPolicyInterval     = "daily"
	dependabotPolicyLimit        = 10
)

// dependabotEcosystemPattern binds the official package-ecosystem value form:
// lowercase kebab. The closed value set is documentation of the home, not a
// compile-time list, so a new official ecosystem never requires a decoder edit.
var dependabotEcosystemPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// dependabotDirectoryPattern binds the official directory form: the repository
// root "/" or a nested directory below it, never a parent traversal. A single
// leading dot per segment is allowed because official manifests live in dotted
// directories (the devcontainers ecosystem scans /.devcontainer); the grammar
// still rejects "..", "." and any traversal shape, since a segment may carry at
// most one leading dot before its first alphanumeric character.
var dependabotDirectoryPattern = regexp.MustCompile(`^/(?:\.?[a-z0-9]+(?:-[a-z0-9]+)*(?:/\.?[a-z0-9]+(?:-[a-z0-9]+)*)*)?$`)

// dependabotSchedule is the schedule block of one update entry.
type dependabotSchedule struct {
	Interval string `yaml:"interval"`
}

// dependabotUpdate is one canonical update entry of the governed document. The
// field order is the emitted key order: the render is deterministic by
// declaration, never by map iteration.
type dependabotUpdate struct {
	PackageEcosystem      string             `yaml:"package-ecosystem"`
	Directory             string             `yaml:"directory"`
	TargetBranch          string             `yaml:"target-branch"`
	Schedule              dependabotSchedule `yaml:"schedule"`
	OpenPullRequestsLimit int                `yaml:"open-pull-requests-limit"`
}

// dependabotDocument is the typed form of one fragment: the core fragment
// carries the document skeleton and an empty update list, every area and
// concern fragment carries its updates without restating the skeleton. Unknown
// keys are rejected, so no fragment can smuggle a per-tenant setting into the
// governed surface.
type dependabotDocument struct {
	Version int                `yaml:"version"`
	Updates []dependabotUpdate `yaml:"updates"`
}

// decodeDependabotFragment strictly decodes one fragment document.
func decodeDependabotFragment(name string, contents []byte) (dependabotDocument, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(contents))
	decoder.KnownFields(true)
	var document dependabotDocument
	if err := decoder.Decode(&document); err != nil {
		if errors.Is(err, io.EOF) {
			return dependabotDocument{}, fmt.Errorf("the dependabot fragment %s is empty", name)
		}
		return dependabotDocument{}, fmt.Errorf("the dependabot fragment %s must contain one valid YAML mapping with known keys: %w", name, err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return dependabotDocument{}, fmt.Errorf("the dependabot fragment %s must contain exactly one YAML document", name)
	}
	return document, nil
}

// validateDependabotEntry proves the policy and shape of one update entry.
func validateDependabotEntry(fragment string, entry dependabotUpdate) error {
	if !dependabotEcosystemPattern.MatchString(entry.PackageEcosystem) {
		return fmt.Errorf("the dependabot fragment %s carries the package-ecosystem %q, which is not a lowercase kebab ecosystem value", fragment, entry.PackageEcosystem)
	}
	if !dependabotDirectoryPattern.MatchString(entry.Directory) {
		return fmt.Errorf("the dependabot fragment %s carries the directory %q for %s, which is not a repository-rooted path without parent traversal", fragment, entry.Directory, entry.PackageEcosystem)
	}
	if entry.TargetBranch != dependabotPolicyTargetBranch {
		return fmt.Errorf("the dependabot fragment %s deviates from the fleet policy: target-branch must be %q, got %q", fragment, dependabotPolicyTargetBranch, entry.TargetBranch)
	}
	if entry.Schedule.Interval != dependabotPolicyInterval {
		return fmt.Errorf("the dependabot fragment %s deviates from the fleet policy: schedule.interval must be %q, got %q", fragment, dependabotPolicyInterval, entry.Schedule.Interval)
	}
	if entry.OpenPullRequestsLimit != dependabotPolicyLimit {
		return fmt.Errorf("the dependabot fragment %s deviates from the fleet policy: open-pull-requests-limit must be %d, got %d", fragment, dependabotPolicyLimit, entry.OpenPullRequestsLimit)
	}
	return nil
}

// dependabotEncode is the encoder seam of the governed document. The default
// binds the YAML authority of the file family: a typed round-trip with
// two-space indentation and an explicit stream Close, so a broken stream can
// never truncate the governed bytes. A failed Encode and a failed Close carry
// one error variable, and a YAML library panic on hostile input converts
// fail-closed into the same encode error — the render core never crashes the
// verifier or the provisioning CLI. Tests replace the seam to prove the
// render's encode-error path.
var dependabotEncode = func(document any) (contents []byte, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			contents, err = nil, fmt.Errorf("encode the governed dependabot document: %v", recovered)
		}
	}()
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	err = encoder.Encode(document)
	if closeErr := encoder.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return nil, fmt.Errorf("encode the governed dependabot document: %w", err)
	}
	return out.Bytes(), nil
}

// RenderDependabotGovernedFile composes the governed dependabot file of a
// tenant by parsing every bound fragment with the YAML authority of the file
// family, merging the typed update lists in fragment order, and re-encoding
// the document from the canonical types. It is fail-closed: an invalid
// fragment list, an unreadable or malformed fragment, an unknown key, a core
// without its skeleton or carrying entries, an area or concern fragment
// without entries or restating the skeleton, an entry violating the fleet
// policy or the ecosystem and directory grammars, a duplicate
// (package-ecosystem, directory) pair across fragments, and a failing document
// encode are errors, never a weakened output. The render is deterministic: the
// same fragment list at the same home pin produces the same bytes.
func RenderDependabotGovernedFile(readHome func(path string) ([]byte, error), fragments []string, homeSHA string) ([]byte, error) {
	if err := ValidateCanonicalFragments(fragments); err != nil {
		return nil, fmt.Errorf("the fragment list %s", err)
	}
	composed := dependabotDocument{Version: 0}
	seen := make(map[string]struct{}, len(fragments))
	for index, fragment := range fragments {
		path := dependabotTreeRoot + "/" + fragment + dependabotFragmentSuffix
		contents, err := readHome(path)
		if err != nil {
			return nil, fmt.Errorf("read the fragment %s: %w", fragment, err)
		}
		document, err := decodeDependabotFragment(fragment, contents)
		if err != nil {
			return nil, err
		}
		if index == 0 {
			if document.Version != 2 {
				return nil, fmt.Errorf("the dependabot core fragment must carry the document skeleton version 2, got %d", document.Version)
			}
			if len(document.Updates) != 0 {
				return nil, fmt.Errorf("the dependabot core fragment must carry an empty updates list; ecosystem entries belong to area fragments")
			}
			composed.Version = document.Version
			continue
		}
		if document.Version != 0 {
			return nil, fmt.Errorf("the dependabot fragment %s restates the document skeleton owned by the core", fragment)
		}
		if len(document.Updates) == 0 {
			return nil, fmt.Errorf("the dependabot fragment %s carries no update entry", fragment)
		}
		for _, entry := range document.Updates {
			if err := validateDependabotEntry(fragment, entry); err != nil {
				return nil, err
			}
			key := entry.PackageEcosystem + "|" + entry.Directory
			if _, found := seen[key]; found {
				return nil, fmt.Errorf("the dependabot fragment %s restates the update entry %s of another fragment", fragment, key)
			}
			seen[key] = struct{}{}
			composed.Updates = append(composed.Updates, entry)
		}
	}
	var region strings.Builder
	region.WriteString(fmt.Sprintf(dependabotHeaderFormat, strings.Join(fragments, " + "), homeSHA))
	document, err := dependabotEncode(composed)
	if err != nil {
		return nil, err
	}
	region.WriteString(string(document))
	return []byte(region.String()), nil
}
