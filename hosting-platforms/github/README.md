# hosting-platforms/github

The GitHub area of the `repository-governance` home. Everything a repository
carries that GitHub resolves or requires physically lives here exactly once:
the reusable workflow payloads, the composite actions, the hash-pinned
canonical callers, and the canonical file family.

## Layout

| Path | Content |
|---|---|
| `workflows/CONTRACT.md` | The binding contract of the workflow family: trigger surface, permission model, check-context model, binding seams, pin lifecycle |
| `workflows/callers/` | The canonical, hash-pinned callers, one directory per family: `shared/` (the language-agnostic masters `dependency-review.yml`, `release-config.yml`, `canonical-conformance.yml`), `go/` (`ci.yml`, `ci-full.yml`, `codeql.yml`); each directory publishes its own `caller-hashes.json` record |
| `actions/CONTRACT.md` | The binding contract of the composite action family |
| `files/gitattributes/.gitattributes` | The byte-identical line-ending contract |
| `files/gitignore/` | The fragment tree (`core.gitignore` plus `<area>/core.gitignore` and `<area>/<concern>.gitignore`), composed at bind time into one physical tenant file |
| `files/lefthook/lefthook.yml` | The canonical hook core (calls only the Git CLI); bound blocks compose at render time |
| `files/dependabot/` | The fragment tree (`core.dependabot.yml` plus `<area>/core.dependabot.yml` and `<area>/<concern>.dependabot.yml`), one area per official package ecosystem, composed at bind time into the complete governed `.github/dependabot.yml` — or declared unmanaged with a reason where no official ecosystem applies |
| `files/codeowners/CODEOWNERS.tmpl` | The ownership template; values render from the tenant's binding manifest |

The payloads and composite actions themselves live at the platform-enforced
execution locations (`.github/workflows/`, `.github/actions/`), because GitHub
reads no subfolders; the contract-test set in `internal/packaging` binds the
addresses to this contract.

## Adoption

A tenant adopts the surface by carrying the thin callers, the canonical files,
the tool pins, and the schema-validated configuration seam — never copied
logic. The binding manifest (`repo-bindings.json`) records the tenant's pins,
and the "Canonical conformance" check proves them fail-closed on every pull
request.
