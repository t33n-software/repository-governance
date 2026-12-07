package canonical

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

// codeownersTemplatePath is the home-relative path of the ownership template.
const codeownersTemplatePath = "hosting-platforms/github/files/codeowners/CODEOWNERS.tmpl"

// codeownersToken is the render token the template carries for the default
// owner value.
const codeownersToken = "{{defaultOwner}}"

// fileTopics maps each byte-identical canonical file topic to its
// home-relative master path. The dependabot topic left this table with the
// fragment composition form: its binding carries a fragment list or an
// unmanaged declaration, which a fixed master row cannot express, so it is
// proved through verifyDependabot instead.
var fileTopics = []struct {
	topic    string
	homePath string
	binding  func(FileBindings) FileBinding
}{
	{topic: "lefthook", homePath: "hosting-platforms/github/files/lefthook/lefthook.yml", binding: func(f FileBindings) FileBinding { return f.Lefthook }},
	{topic: "gitattributes", homePath: "hosting-platforms/github/files/gitattributes/.gitattributes", binding: func(f FileBindings) FileBinding { return f.Gitattributes }},
}

// verifyFiles proves the canonical file family: byte-identical topics compare
// by hash against both the home master and the declared hash; the gitignore
// topic re-renders the bound fragment list and proves the governed region of
// the tenant file byte-exact.
func (v Verifier) verifyFiles(bindings Bindings) []Finding {
	findings := make([]Finding, 0)
	for _, topic := range fileTopics {
		findings = append(findings, v.verifyFileTopic(bindings.Files, topic.topic, topic.homePath, topic.binding)...)
	}
	findings = append(findings, v.verifyDependabot(bindings)...)
	findings = append(findings, v.verifyGitignore(bindings)...)
	return findings
}

// verifyDependabot proves the dependabot topic in its declared form: a
// managed binding renders the bound fragment list fail-closed from the
// pinned home tree, matches the bound hash, and the tenant file must equal
// the render byte for byte (the governed file carries no free block); an
// unmanaged binding is proven by the physical absence of the file at the
// bound path — a present file beside managed:false is drift, never a pass.
func (v Verifier) verifyDependabot(bindings Bindings) []Finding {
	check := "file dependabot"
	declared := bindings.Files.Dependabot
	if !declared.Managed {
		if _, err := v.ReadTenant(declared.Path); err == nil {
			return []Finding{mismatchFinding(check,
				fmt.Sprintf("the tenant carries %s although the manifest declares the dependabot family unmanaged (%s)", declared.Path, declared.Reason))}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return []Finding{readErrorFinding(check, declared.Path, err)}
		}
		return nil
	}
	rendered, err := RenderDependabotGovernedFile(v.ReadHome, declared.Fragments, bindings.Home.SHA)
	if err != nil {
		return []Finding{mismatchFinding(check, fmt.Sprintf("the bound fragments do not render: %v", err))}
	}
	if hash := Sum256Hex(rendered); hash != declared.SHA256 {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the rendered dependabot file hash %s diverges from the bound hash %s", hash, declared.SHA256))}
	}
	tenantContents, err := v.ReadTenant(declared.Path)
	if err != nil {
		return []Finding{readErrorFinding(check, declared.Path, err)}
	}
	if !bytes.Equal(tenantContents, rendered) {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the tenant %s diverges from the rendered governed dependabot file", declared.Path))}
	}
	return nil
}

// verifyFileTopic runs the proofs of one byte-identical canonical file topic.
func (v Verifier) verifyFileTopic(files FileBindings, topic, homePath string, binding func(FileBindings) FileBinding) []Finding {
	check := "file " + topic
	declared := binding(files)

	homeContents, err := v.ReadHome(homePath)
	if err != nil {
		return []Finding{readErrorFinding(check, homePath, err)}
	}
	if hash := Sum256Hex(homeContents); hash != declared.SHA256 {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the canonical %s hash %s diverges from the bound hash %s", topic, hash, declared.SHA256))}
	}

	tenantContents, err := v.ReadTenant(declared.Path)
	if err != nil {
		return []Finding{readErrorFinding(check, declared.Path, err)}
	}
	if hash := Sum256Hex(tenantContents); hash != declared.SHA256 {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the tenant %s hash %s diverges from the bound hash %s", declared.Path, hash, declared.SHA256))}
	}
	return nil
}

// verifyGitignore proves the gitignore topic: the bound fragment list renders
// fail-closed from the pinned home tree, the rendered governed region matches
// the bound hash, the tenant file carries the region as a verbatim prefix
// with the free project block below the mark, and — where the license-hub
// class is bound — the composed tenant file never ignores the protected
// license family.
func (v Verifier) verifyGitignore(bindings Bindings) []Finding {
	check := "file gitignore"
	declared := bindings.Files.Gitignore

	rendered, err := RenderGitignoreGovernedRegion(v.ReadHome, declared.Fragments, bindings.Home.SHA)
	if err != nil {
		return []Finding{mismatchFinding(check, fmt.Sprintf("the bound fragments do not render: %v", err))}
	}
	if hash := Sum256Hex(rendered); hash != declared.SHA256 {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the rendered governed region hash %s diverges from the bound hash %s", hash, declared.SHA256))}
	}

	tenantContents, err := v.ReadTenant(declared.Path)
	if err != nil {
		return []Finding{readErrorFinding(check, declared.Path, err)}
	}
	if !strings.HasPrefix(string(tenantContents), string(rendered)) {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the tenant %s does not carry the rendered governed region as a verbatim prefix", declared.Path))}
	}

	if bindings.Class.LicenseHub {
		if violations := GitignoreLicenseViolations(tenantContents); len(violations) > 0 {
			return []Finding{mismatchFinding(check,
				fmt.Sprintf("the tenant %s ignores the protected license family: %s", declared.Path, strings.Join(violations, ", ")))}
		}
	}
	return nil
}

// verifyCodeowners proves the tenant's ownership file is the exact render of
// the canonical template with the manifest's values.
func (v Verifier) verifyCodeowners(bindings Bindings) []Finding {
	check := "codeowners"
	templateContents, err := v.ReadHome(codeownersTemplatePath)
	if err != nil {
		return []Finding{readErrorFinding(check, codeownersTemplatePath, err)}
	}
	template := string(templateContents)
	if !strings.Contains(template, codeownersToken) {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the canonical template carries no %s token", codeownersToken))}
	}
	rendered := strings.ReplaceAll(template, codeownersToken, bindings.Codeowners.DefaultOwner)
	tenantContents, err := v.ReadTenant(bindings.Codeowners.Path)
	if err != nil {
		return []Finding{readErrorFinding(check, bindings.Codeowners.Path, err)}
	}
	if string(tenantContents) != rendered {
		return []Finding{mismatchFinding(check,
			fmt.Sprintf("the tenant %s is not the materialization of the canonical template with the bound values", bindings.Codeowners.Path))}
	}
	return nil
}
