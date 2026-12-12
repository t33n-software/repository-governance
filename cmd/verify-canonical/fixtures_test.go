package main

import (
	"strings"
)

// minimalBindings is the smallest manifest that decodes.
func minimalBindings() string {
	return `{
  "schemaVersion": 4,
  "home": { "repository": "t33n-software/repository-governance", "sha": "89be739ee8a1d1ed6ebbe97dd1556a253477d242" },
  "class": { "qualityGates": "linux-only", "codeScanning": true, "licenseHub": false },
  "callers": [
    {
      "file": ".github/workflows/ci.yml",
      "master": "hosting-platforms/github/workflows/callers/go/ci.yml",
      "sha256": "f29a65bd73fe575b159123a9d4bebed86ab4eebe3c5dc5dac31c96e7fb7c4c4a"
    }
  ],
  "files": {
    "lefthook": { "path": "lefthook.yml", "sha256": "` + strings.Repeat("a", 64) + `" },
    "gitattributes": { "path": ".gitattributes", "sha256": "` + strings.Repeat("b", 64) + `" },
    "gitignore": { "path": ".gitignore", "fragments": ["core"], "sha256": "` + strings.Repeat("c", 64) + `" },
    "dependabot": { "path": ".github/dependabot.yml", "fragments": ["core", "gomod/core"], "sha256": "` + strings.Repeat("d", 64) + `" }
  },
  "codeowners": { "path": ".github/CODEOWNERS", "defaultOwner": "@CyberT33N" },
  "quality": { "config": "git-governance.quality.json", "schemaVersion": 4 },
  "tools": { "module": "tools/go.mod", "catalogVersion": 1 }
}`
}

// minimalBindingsWithToolchain extends the smallest manifest with the
// territory config-topic binding.
func minimalBindingsWithToolchain() string {
	return `{
  "schemaVersion": 4,
  "home": { "repository": "t33n-software/repository-governance", "sha": "89be739ee8a1d1ed6ebbe97dd1556a253477d242" },
  "class": { "qualityGates": "linux-only", "codeScanning": true, "licenseHub": false },
  "callers": [
    {
      "file": ".github/workflows/ci.yml",
      "master": "hosting-platforms/github/workflows/callers/go/ci.yml",
      "sha256": "f29a65bd73fe575b159123a9d4bebed86ab4eebe3c5dc5dac31c96e7fb7c4c4a"
    }
  ],
  "files": {
    "lefthook": { "path": "lefthook.yml", "sha256": "` + strings.Repeat("a", 64) + `" },
    "gitattributes": { "path": ".gitattributes", "sha256": "` + strings.Repeat("b", 64) + `" },
    "gitignore": { "path": ".gitignore", "fragments": ["core"], "sha256": "` + strings.Repeat("c", 64) + `" },
    "dependabot": { "path": ".github/dependabot.yml", "fragments": ["core", "gomod/core"], "sha256": "` + strings.Repeat("d", 64) + `" }
  },
  "codeowners": { "path": ".github/CODEOWNERS", "defaultOwner": "@CyberT33N" },
  "quality": { "config": "git-governance.quality.json", "schemaVersion": 4 },
  "tools": { "module": "tools/go.mod", "catalogVersion": 1 },
  "toolchain": {
    "territory": { "repository": "t33n-software/node-quality-authority", "sha": "1234567890123456789012345678901234567890" },
    "registry": { "path": "configs/registry.json", "sha256": "` + strings.Repeat("1", 64) + `" },
    "category": "single-project/bundler-owned",
    "artifacts": [
      { "family": "tsconfig", "path": "tsconfig.base.json", "sha256": "` + strings.Repeat("2", 64) + `" }
    ],
    "sourceRoots": ["src"]
  }
}`
}

// compositionBindingsManifest extends the toolchain manifest with one
// composition binding (a fragment list plus its pinned home registry).
func compositionBindingsManifest() string {
	return strings.Replace(minimalBindingsWithToolchain(),
		`{ "family": "tsconfig", "path": "tsconfig.base.json", "sha256": "`+strings.Repeat("2", 64)+`" }`,
		`{ "family": "tsconfig", "path": "tsconfig.base.json", "sha256": "`+strings.Repeat("2", 64)+`" },
      { "family": "vscodeignore", "path": ".vscodeignore", "sha256": "`+strings.Repeat("7", 64)+`", "home": "prov", "homeRegistry": { "path": "configs/vscodeignore/registry.json", "sha256": "`+strings.Repeat("8", 64)+`" }, "fragments": ["core", "node/core"] }`, 1)
}
