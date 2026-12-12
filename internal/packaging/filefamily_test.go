package packaging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/t33n-software/repository-governance/v2/internal/canonical"
)

func TestCanonicalFileFamily(t *testing.T) {
	gitattributes := readArtifact(t, "hosting-platforms/github/files/gitattributes/.gitattributes")
	if gitattributes != "* text=auto eol=lf\n"+
		"*.7z filter=lfs diff=lfs merge=lfs -text\n"+
		"*.duckdb filter=lfs diff=lfs merge=lfs -text\n"+
		"*.gguf filter=lfs diff=lfs merge=lfs -text\n"+
		"*.onnx filter=lfs diff=lfs merge=lfs -text\n"+
		"*.parquet filter=lfs diff=lfs merge=lfs -text\n"+
		"*.pdf filter=lfs diff=lfs merge=lfs -text\n"+
		"*.pt filter=lfs diff=lfs merge=lfs -text\n"+
		"*.safetensors filter=lfs diff=lfs merge=lfs -text\n"+
		"*.sqlite filter=lfs diff=lfs merge=lfs -text\n"+
		"*.sqlite3 filter=lfs diff=lfs merge=lfs -text\n"+
		"*.tar filter=lfs diff=lfs merge=lfs -text\n"+
		"*.tar.gz filter=lfs diff=lfs merge=lfs -text\n"+
		"*.tgz filter=lfs diff=lfs merge=lfs -text\n"+
		"*.zip filter=lfs diff=lfs merge=lfs -text\n" {
		t.Fatalf("the gitattributes core drifted: %q", gitattributes)
	}

	lefthook := readArtifact(t, "hosting-platforms/github/files/lefthook/lefthook.yml")
	for _, required := range []string{
		"git-governance --interactive never commit validate --message-file",
		"git-governance --interactive never validate pre-push --remote",
	} {
		if !strings.Contains(lefthook, required) {
			t.Fatalf("the lefthook core must call the Git CLI: %q", required)
		}
	}

}

// TestDependabotFragmentTree proves the dependabot fragment library as
// mechanism, never as a duplicated ecosystem list: the superseded monolith
// variants are gone, the org core carries the skeleton alone, and every area
// and concern fragment composes with the core through the renderer — which
// fails closed on any entry that deviates from the fleet policy or the
// official ecosystem and directory grammars. The catalog of official values
// is documentation in the fragment tree's DESCRIPTION.md, not a compile-time
// list here, so a new official ecosystem never requires a test edit.
func TestDependabotFragmentTree(t *testing.T) {
	root := filepath.Join(repoRoot(t), "hosting-platforms", "github", "files", "dependabot")
	for _, gone := range []string{"dependabot-go.yml", "dependabot-node.yml", "dependabot-shell.yml"} {
		if _, err := os.Stat(filepath.Join(root, gone)); !os.IsNotExist(err) {
			t.Fatalf("the superseded dependabot master %s must not exist", gone)
		}
	}
	areas := 0
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".dependabot.yml") {
			return nil
		}
		relative, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		fragment := filepath.ToSlash(relative)
		if fragment == "core.dependabot.yml" {
			return nil
		}
		areas++
		if _, err := canonical.RenderDependabotGovernedFile(readHomeArtifact(t), []string{"core", strings.TrimSuffix(fragment, ".dependabot.yml")}, gitignoreGoldenPin); err != nil {
			t.Errorf("the fragment %s must compose with the core: %v", fragment, err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk the dependabot fragment tree: %v", err)
	}
	if areas < 34 {
		t.Fatalf("the fragment library must cover the official ecosystem catalog, got %d area fragments", areas)
	}
}

func TestCodeownersTemplateAndMaterialization(t *testing.T) {
	template := readArtifact(t, "hosting-platforms/github/files/codeowners/CODEOWNERS.tmpl")
	if !strings.Contains(template, "{{defaultOwner}}") {
		t.Fatal("the CODEOWNERS template must carry the defaultOwner token")
	}
	rendered := strings.ReplaceAll(template, "{{defaultOwner}}", "@CyberT33N")
	if own := readArtifact(t, ".github/CODEOWNERS"); own != rendered {
		t.Fatalf("the home's own CODEOWNERS is not the materialization of the template:\n%s", own)
	}
}

// TestConventionsTemplate proves the canonical rule-sets conventions README
// template: the full token surface, the canonical section structure, LF-only
// bytes, and value freedom — the template never carries an organization,
// repository, class, or rationale value.
func TestConventionsTemplate(t *testing.T) {
	template := readArtifact(t, "hosting-platforms/github/files/conventions/rule-sets-readme.md.tmpl")
	for _, token := range []string{"{{organization}}", "{{repository}}", "{{class}}", "{{platforms}}", "{{rationale}}"} {
		if !strings.Contains(template, token) {
			t.Fatalf("the conventions template must carry the %s token", token)
		}
	}
	for _, section := range []string{"## Canonical source", "## Family in use", "## Bound rule sets", "## Management"} {
		if !strings.Contains(template, section) {
			t.Fatalf("the conventions template must carry the section %q", section)
		}
	}
	if strings.Contains(template, "\r") {
		t.Fatal("the conventions template must be LF-only")
	}
	if strings.Contains(template, "t33n") {
		t.Fatal("the conventions template must stay organization-agnostic")
	}
}
