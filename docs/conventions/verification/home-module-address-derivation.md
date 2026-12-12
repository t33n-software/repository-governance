# Home module address derivation

**Status:** binding convention of the repository-governance home.

## Rule

The addressable module path of the home is a **fact with an owner surface**: the
`require` line of the tenant's tooling module (`tools/go.mod`). Both canonical
CLIs resolve the home tree through that fact — never through a code-carried
version literal and never through the hosting identity alone.

The binding manifest keeps `home.repository` as the **hosting identity**
(organization and repository on the platform). It is not a module path and must
never be concatenated into one: a home whose required major is at least two is
addressable only through its suffixed module path (organization law
`GO-SCF-020`). Deriving the module path from the hosting identity re-creates
exactly the defect the major suffix exists to prevent — the resolution silently
targets the stale unsuffixed module.

## Bound mechanism

`internal/canonical/homemodule.go` — `HomeModuleAddress(toolsModule, hostingIdentity)`:

1. the candidate identity is `github.com/<home.repository>`;
2. the tenant tooling module is scanned for require directives (block form and
   single-line form, comments stripped, CRLF tolerated);
3. a require matches when its module path equals the candidate (legal only
   below major two, which carries no suffix) or carries the candidate as
   prefix with a numeric `/vN` suffix where N is at least two;
4. everything else fails closed: no home pin, a duplicated home pin, an
   illegal suffix (for example `/v1`), an unterminated require block.

The resolved path is handed to the same self-sufficient module resolution as
before (the download-before-directory-query order is owned by
`docs/conventions/verification/self-sufficient-module-resolution.md`); only the
identity input changed. The verifier's own tool admission already carries the
same discipline: `homeToolPackage` derives the tool package from the home
module declaration of the resolved tree, so the suffix flows through without a
second decision site.

## Selections, not facts

A `modulePath` field in the binding manifest is rejected. The require line
already owns that fact, and declaring it a second time would place an
unproven authority beside the contract file that owns it — the same rule that
forbids a third package-manager authority beside `packageManager` (see
`docs/conventions/verification/repo-bindings-manifest-form.md`).

## Version lifecycle

A new home major is a release act inside the home: the module-path suffix and
the release cut. Tenants move through the governed dependency update lane —
Dependabot updates the `tools/go.mod` require line, the conformance verifier
proves the pinned identity — and no productive code changes anywhere on either
side. While the fleet infrastructure is being built, the home carries no
compatibility layer for superseded majors: an old major simply stops being
pinned.

## Provenance

Organization-wide law: `GO-SCF-020` and the first-party pin-form convention of
`GO_SUPPLY_CHAIN_DEPENDENCY_AUTHORITY_REFERENCE_001` (section 6.1). This
document is the home-local projection; the fleet law is re-referenced by rule
id and never restated as a second authority.

## Verification authority

- The whitebox suite `internal/canonical/homemodule_test.go` (every match
  form, every fail-closed branch).
- The same-package CLI suites `cmd/provision-canonical/resolution_test.go` and
  `cmd/verify-canonical/resolution_test.go` (the seam-observed module identity
  and the two fail-closed resolution paths).
- The canonical quality gate of this home (exactly 100.0 percent statement
  coverage, race, vet, static analysis).

## Do / Don't

- ✅ Do read the home module identity from the tenant's require pin.
- ✅ Do fail closed when the pin is absent, duplicated, or illegally suffixed.
- ❌ Don't concatenate `github.com/` with the hosting identity to obtain a
  module path.
- ❌ Don't carry a major literal in productive code.
- ❌ Don't resolve `latest` at verification time — a floating target has no
  bindable evidence subject.
- ❌ Don't declare a `modulePath` field in the binding manifest.
