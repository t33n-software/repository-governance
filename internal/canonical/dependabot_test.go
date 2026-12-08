package canonical

import (
	"errors"
	"strings"
	"testing"
)

// failingMarshalFragment is the encode-error fixture: the YAML library reports
// a MarshalYAML failure as an Encode error, while an undocumentable type
// panics — the seam converts both shapes into one fail-closed encode error.
type failingMarshalFragment struct{}

// MarshalYAML fails deterministically so the seam's error branch is reachable.
func (failingMarshalFragment) MarshalYAML() (any, error) {
	return nil, errors.New("the fixture marshaler fails")
}

// The binding-class law this fragment family implements (including the
// managed/reason vocabulary and the absence proof) is documented in
// docs/conventions/canonical-file-family/binding-class-taxonomy.md; these
// tests re-reference that surface and the renderer restates none of it.

// dependabotFixtureHome carries a minimal valid fragment tree: the core
// skeleton, two area fragments with one policy entry each, a concern fragment
// with a second directory, and the devcontainers area carrying the official
// dotted directory exception.
func dependabotFixtureHome() map[string][]byte {
	return map[string][]byte{
		"hosting-platforms/github/files/dependabot/core.dependabot.yml":                []byte("version: 2\nupdates: []\n"),
		"hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml":          []byte("updates:\n  - package-ecosystem: gomod\n    directory: /\n    target-branch: develop\n    schedule:\n      interval: daily\n    open-pull-requests-limit: 10\n"),
		"hosting-platforms/github/files/dependabot/gomod/tools.dependabot.yml":         []byte("updates:\n  - package-ecosystem: gomod\n    directory: /tools\n    target-branch: develop\n    schedule:\n      interval: daily\n    open-pull-requests-limit: 10\n"),
		"hosting-platforms/github/files/dependabot/github-actions/core.dependabot.yml": []byte("updates:\n  - package-ecosystem: github-actions\n    directory: /\n    target-branch: develop\n    schedule:\n      interval: daily\n    open-pull-requests-limit: 10\n"),
		"hosting-platforms/github/files/dependabot/devcontainers/core.dependabot.yml":  []byte("updates:\n  - package-ecosystem: devcontainers\n    directory: /.devcontainer\n    target-branch: develop\n    schedule:\n      interval: daily\n    open-pull-requests-limit: 10\n"),
	}
}

// readDependabotFixture reads the fixture tree fail-closed on unknown paths.
func readDependabotFixture(home map[string][]byte) func(path string) ([]byte, error) {
	return func(path string) ([]byte, error) {
		contents, found := home[path]
		if !found {
			return nil, errors.New("no such home file: " + path)
		}
		return contents, nil
	}
}

// dependabotEntry renders one policy-conform entry text for mutation fixtures.
func dependabotEntry(ecosystem, directory string) string {
	return "updates:\n  - package-ecosystem: " + ecosystem + "\n    directory: " + directory +
		"\n    target-branch: develop\n    schedule:\n      interval: daily\n    open-pull-requests-limit: 10\n"
}

func TestDependabotEncodeSeam(t *testing.T) {
	t.Run("the default seam encodes the document bytes", func(t *testing.T) {
		encoded, err := dependabotEncode(dependabotDocument{Version: 2, Updates: []dependabotUpdate{{PackageEcosystem: "gomod", Directory: "/", TargetBranch: dependabotPolicyTargetBranch, Schedule: dependabotSchedule{Interval: dependabotPolicyInterval}, OpenPullRequestsLimit: dependabotPolicyLimit}}})
		if err != nil {
			t.Fatalf("dependabotEncode: %v", err)
		}
		if !strings.Contains(string(encoded), "version: 2\n") || !strings.Contains(string(encoded), "package-ecosystem: gomod") {
			t.Fatalf("encoded = %q", encoded)
		}
	})

	t.Run("the default seam surfaces a marshal error", func(t *testing.T) {
		if _, err := dependabotEncode(map[string]any{"updates": failingMarshalFragment{}}); err == nil || !strings.Contains(err.Error(), "encode the governed dependabot document: the fixture marshaler fails") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("the default seam converts a library panic fail-closed", func(t *testing.T) {
		if _, err := dependabotEncode(map[string]any{"updates": func() {}}); err == nil || !strings.Contains(err.Error(), "encode the governed dependabot document") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("a failing encode seam aborts the render fail-closed", func(t *testing.T) {
		original := dependabotEncode
		defer func() { dependabotEncode = original }()
		dependabotEncode = func(document any) ([]byte, error) {
			return nil, errors.New("boom")
		}
		if _, err := RenderDependabotGovernedFile(readDependabotFixture(dependabotFixtureHome()), []string{"core"}, "0123456789abcdef0123456789abcdef01234567"); err == nil || !strings.Contains(err.Error(), "boom") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestRenderDependabotGovernedFilePass(t *testing.T) {
	const pin = "0123456789abcdef0123456789abcdef01234567"
	rendered, err := RenderDependabotGovernedFile(
		readDependabotFixture(dependabotFixtureHome()),
		[]string{"core", "gomod/core", "gomod/tools", "github-actions/core"},
		pin,
	)
	if err != nil {
		t.Fatalf("RenderDependabotGovernedFile: %v", err)
	}
	out := string(rendered)
	if !strings.HasPrefix(out, "# canonical: dependabot core + gomod/core + gomod/tools + github-actions/core @ "+pin+" — governed file, do not edit\n") {
		t.Fatalf("the header names the fragment list and the home pin, got:\n%s", out)
	}
	if !strings.Contains(out, "version: 2\n") {
		t.Fatalf("the render must carry the core skeleton version, got:\n%s", out)
	}
	// The entries appear in fragment order, each exactly once.
	order := []string{"package-ecosystem: gomod\n    directory: /\n", "package-ecosystem: gomod\n    directory: /tools\n", "package-ecosystem: github-actions"}
	position := 0
	for _, marker := range order {
		index := strings.Index(out[position:], marker)
		if index < 0 {
			t.Fatalf("the entry %q is missing or out of fragment order:\n%s", marker, out)
		}
		position += index + len(marker)
	}
	if strings.Count(out, "package-ecosystem:") != 3 {
		t.Fatalf("every bound entry appears exactly once:\n%s", out)
	}
	// Determinism: the same fragment list at the same pin renders the same bytes.
	again, err := RenderDependabotGovernedFile(readDependabotFixture(dependabotFixtureHome()), []string{"core", "gomod/core", "gomod/tools", "github-actions/core"}, pin)
	if err != nil || string(again) != out {
		t.Fatalf("the render must be deterministic, err = %v", err)
	}
}

func TestRenderDependabotGovernedFileDevcontainersDirectory(t *testing.T) {
	// The official dotted manifest directory of the devcontainers ecosystem is
	// the one lawful non-plain segment on this surface.
	const pin = "0123456789abcdef0123456789abcdef01234567"
	rendered, err := RenderDependabotGovernedFile(readDependabotFixture(dependabotFixtureHome()), []string{"core", "devcontainers/core"}, pin)
	if err != nil {
		t.Fatalf("RenderDependabotGovernedFile: %v", err)
	}
	if !strings.Contains(string(rendered), "directory: /.devcontainer") {
		t.Fatalf("the devcontainers entry must carry its official directory:\n%s", rendered)
	}
}

// TestValidateAdoptionUnion proves every branch of the class motif directly:
// the shared path check, the three unmanaged exclusions plus its accepted
// form, the managed-side reason rejection, the fragment and hash requirements,
// and the accepted managed form. The motif serves every adoption-union topic
// under docs/conventions/canonical-file-family/binding-class-taxonomy.md, so
// its proof runs against the motif itself, not only through manifest vectors.
func TestValidateAdoptionUnion(t *testing.T) {
	managedFalse, managedTrue := false, true
	tests := []struct {
		name    string
		binding adoptionUnionJSON
		message string
	}{
		{
			name:    "bad path",
			binding: adoptionUnionJSON{Path: "../escape", Fragments: []string{"core"}, SHA256: strings.Repeat("a", 64)},
			message: "files.dependabot.path must not contain parent traversal",
		},
		{
			name:    "unmanaged with fragments",
			binding: adoptionUnionJSON{Path: ".github/dependabot.yml", Managed: &managedFalse, Reason: "none applies", Fragments: []string{"core"}},
			message: "an unmanaged binding must not carry fragments",
		},
		{
			name:    "unmanaged with sha256",
			binding: adoptionUnionJSON{Path: ".github/dependabot.yml", Managed: &managedFalse, Reason: "none applies", SHA256: strings.Repeat("a", 64)},
			message: "an unmanaged binding must not carry a sha256",
		},
		{
			name:    "unmanaged missing reason",
			binding: adoptionUnionJSON{Path: ".github/dependabot.yml", Managed: &managedFalse},
			message: "files.dependabot.reason must name the reason",
		},
		{
			name:    "unmanaged accepted",
			binding: adoptionUnionJSON{Path: ".github/dependabot.yml", Managed: &managedFalse, Reason: "none applies"},
		},
		{
			name:    "managed explicit with reason",
			binding: adoptionUnionJSON{Path: ".github/dependabot.yml", Managed: &managedTrue, Reason: "shadow metadata", Fragments: []string{"core"}, SHA256: strings.Repeat("a", 64)},
			message: "a managed binding must not carry a reason",
		},
		{
			name:    "managed without fragments",
			binding: adoptionUnionJSON{Path: ".github/dependabot.yml", SHA256: strings.Repeat("a", 64)},
			message: "a managed binding must carry at least the core fragment",
		},
		{
			name:    "managed with an invalid fragment name",
			binding: adoptionUnionJSON{Path: ".github/dependabot.yml", Fragments: []string{"core", "Bad Fragment"}, SHA256: strings.Repeat("a", 64)},
			message: "files.dependabot.fragments must be a canonical fragment name",
		},
		{
			name:    "managed with a bad hash",
			binding: adoptionUnionJSON{Path: ".github/dependabot.yml", Fragments: []string{"core"}, SHA256: "aa"},
			message: "files.dependabot.sha256 must be a lowercase SHA-256 hex digest",
		},
		{
			name:    "managed accepted",
			binding: adoptionUnionJSON{Path: ".github/dependabot.yml", Fragments: []string{"core", "gomod/core"}, SHA256: strings.Repeat("a", 64)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validateAdoptionUnion("files.dependabot", test.binding)
			if test.message == "" {
				if err != nil {
					t.Fatalf("expected acceptance, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("err = %v, want %q", err, test.message)
			}
		})
	}
}

func TestRenderDependabotGovernedFileRejections(t *testing.T) {
	const pin = "0123456789abcdef0123456789abcdef01234567"

	tests := []struct {
		name      string
		mutate    func(map[string][]byte)
		fragments []string
		message   string
	}{
		{
			name:      "invalid fragment list",
			fragments: []string{"gomod/core"},
			message:   "must begin with the core fragment",
		},
		{
			name:      "unreadable fragment",
			fragments: []string{"core", "unknown/area"},
			message:   "read the fragment unknown/area",
		},
		{
			name: "empty fragment",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte("")
			},
			fragments: []string{"core", "gomod/core"},
			message:   "is empty",
		},
		{
			name: "malformed fragment",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte("updates: [oops\n")
			},
			fragments: []string{"core", "gomod/core"},
			message:   "must contain one valid YAML mapping",
		},
		{
			name: "unknown key",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte(dependabotEntry("gomod", "/") + "ignore: [everything]\n")
			},
			fragments: []string{"core", "gomod/core"},
			message:   "known keys",
		},
		{
			name: "two documents",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte(dependabotEntry("gomod", "/") + "---\nversion: 2\n")
			},
			fragments: []string{"core", "gomod/core"},
			message:   "exactly one YAML document",
		},
		{
			name: "core without the skeleton version",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/core.dependabot.yml"] = []byte("version: 1\nupdates: []\n")
			},
			fragments: []string{"core"},
			message:   "must carry the document skeleton version 2",
		},
		{
			name: "core carrying entries",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/core.dependabot.yml"] = []byte("version: 2\nupdates:\n  - package-ecosystem: gomod\n    directory: /\n    target-branch: develop\n    schedule:\n      interval: daily\n    open-pull-requests-limit: 10\n")
			},
			fragments: []string{"core"},
			message:   "must carry an empty updates list",
		},
		{
			name: "area restating the skeleton",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte("version: 2\n" + dependabotEntry("gomod", "/"))
			},
			fragments: []string{"core", "gomod/core"},
			message:   "restates the document skeleton",
		},
		{
			name: "area without entries",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte("updates: []\n")
			},
			fragments: []string{"core", "gomod/core"},
			message:   "carries no update entry",
		},
		{
			name: "uppercase ecosystem",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte(dependabotEntry("GoMod", "/"))
			},
			fragments: []string{"core", "gomod/core"},
			message:   "not a lowercase kebab ecosystem value",
		},
		{
			name: "unrooted directory",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte(dependabotEntry("gomod", "tools"))
			},
			fragments: []string{"core", "gomod/core"},
			message:   "not a repository-rooted path",
		},
		{
			name: "traversal directory",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte(dependabotEntry("gomod", "/../etc"))
			},
			fragments: []string{"core", "gomod/core"},
			message:   "not a repository-rooted path",
		},
		{
			name: "deviating target branch",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte(strings.Replace(dependabotEntry("gomod", "/"), "target-branch: develop", "target-branch: main", 1))
			},
			fragments: []string{"core", "gomod/core"},
			message:   "target-branch must be",
		},
		{
			name: "deviating interval",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte(strings.Replace(dependabotEntry("gomod", "/"), "interval: daily", "interval: weekly", 1))
			},
			fragments: []string{"core", "gomod/core"},
			message:   "schedule.interval must be",
		},
		{
			name: "deviating limit",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/core.dependabot.yml"] = []byte(strings.Replace(dependabotEntry("gomod", "/"), "open-pull-requests-limit: 10", "open-pull-requests-limit: 5", 1))
			},
			fragments: []string{"core", "gomod/core"},
			message:   "open-pull-requests-limit must be",
		},
		{
			name: "duplicate entry across fragments",
			mutate: func(home map[string][]byte) {
				home["hosting-platforms/github/files/dependabot/gomod/tools.dependabot.yml"] = []byte(dependabotEntry("gomod", "/"))
			},
			fragments: []string{"core", "gomod/core", "gomod/tools"},
			message:   "restates the update entry gomod|/",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := dependabotFixtureHome()
			if test.mutate != nil {
				test.mutate(home)
			}
			if _, err := RenderDependabotGovernedFile(readDependabotFixture(home), test.fragments, pin); err == nil {
				t.Fatalf("expected a rejection containing %q", test.message)
			} else if !strings.Contains(err.Error(), test.message) {
				t.Fatalf("error %q does not contain %q", err.Error(), test.message)
			}
		})
	}
}
