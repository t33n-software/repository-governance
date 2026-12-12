package packaging

import (
	"testing"

	"github.com/t33n-software/repository-governance/v2/internal/canonical"
)

// TestHomeDependabotIsTheRenderedComposition proves the home's own governed
// dependabot file is the rendered composition of its bound fragment list at
// its bound home pin, and that the bound hash matches the rendered bytes —
// the dependabot sibling of TestHomeGitignoreIsTheRenderedComposition under
// the adoption-union class law in
// docs/conventions/canonical-file-family/binding-class-taxonomy.md. The
// governed file carries no free block, so the proof is byte equality of the
// complete file, not a prefix.
func TestHomeDependabotIsTheRenderedComposition(t *testing.T) {
	manifest := readArtifact(t, "repo-bindings.json")
	bindings, err := canonical.DecodeBindings([]byte(manifest))
	if err != nil {
		t.Fatalf("the home's own binding manifest must decode: %v", err)
	}
	if !bindings.Files.Dependabot.Managed {
		t.Fatal("the home binds the dependabot family managed and must prove the render")
	}
	rendered, err := canonical.RenderDependabotGovernedFile(readHomeArtifact(t), bindings.Files.Dependabot.Fragments, bindings.Home.SHA)
	if err != nil {
		t.Fatalf("the home's bound dependabot fragments must render: %v", err)
	}
	if hash := canonical.Sum256Hex(rendered); hash != bindings.Files.Dependabot.SHA256 {
		t.Fatalf("the home's bound dependabot hash diverges from the rendered file: %s != %s", hash, bindings.Files.Dependabot.SHA256)
	}
	if own := readArtifact(t, bindings.Files.Dependabot.Path); own != string(rendered) {
		t.Fatal("the home's own .github/dependabot.yml is not the rendered composition of its bound fragments")
	}
}
