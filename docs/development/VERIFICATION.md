# Verification

This document is the verification contract of the `repository-governance`
home. Every gate is fail-closed: a missing or failing check is never a pass.

## The quality lane

The home is a tenant of the fleet quality lane. The canonical gate set runs
through the pinned `quality-gate` tool — identically locally, in the Lefthook
pre-push lane, and in CI through the home's own caller:

```bash
go tool -modfile tools/go.mod quality-gate
```

The gate set covers the controlled toolchain assertion, module and tool
verification, formatting, lint, typecheck, the unit and contract tests, the
race detector, static analysis, vulnerability analysis, the boundary fuzz
lane (`FuzzDecodeBindings`), the Lefthook configuration validation, the
build-and-smoke of `cmd/verify-canonical`, and the in-process exact
100.0-percent statement-coverage gate.

## The conformance verifier

`cmd/verify-canonical` is the home's proof-of-carrying engine, consumed by
tenants as a tool pin and wired as the required check "Canonical
conformance":

```bash
go tool -modfile tools/go.mod verify-canonical --repo .
```

The flag parser accepts both the space-separated form shown above and the
`--repo=<path>` assignment form; a flag without a value is a usage error.

The verifier is environment-self-sufficient: it provisions every module it
reads (its own home module and the canonical catalog module) through the
tenant's integrity-pinned tooling channel and never trusts a warm module
cache, so it runs identically in cold-cache CI lanes. The bound mechanism
and its regression evidence are the convention
`docs/conventions/verification/self-sufficient-module-resolution.md`. The
home module is addressed through the identity the tenant's tooling module
pins in its require line — fail-closed, never through the hosting identity,
never through a code-carried version literal — as the convention
`docs/conventions/verification/home-module-address-derivation.md` binds.

On a tenant pull request it proves, fail-closed:

1. every declared caller file's SHA-256 equals the bound hash, the canonical
   master's hash, and the home's published caller-hashes record, and the
   caller references the payload by the bound full-length home SHA;
2. the tenant's `git-governance.quality.json` strictly decodes and carries the
   pinned schema version (the semantic gate rules are owned by the producer
   home that executes the gate);
3. the tenant's `go.mod` carries an explicit, well-formed `toolchain`
   directive — the Go-native selector the payloads and the controlled-Go
   setup action resolve fail-closed and install exactly through
   `go-version` (never the `go` directive, never the latest patch);
4. the canonical file family matches the bound hashes — byte-identical for
   `lefthook.yml` and `.gitattributes`; the `.gitignore` topic re-renders the
   bound fragment list from the pinned home tree and proves the rendered
   governed region byte-exact against the bound hash and as a verbatim prefix
   of the tenant file; the `.github/dependabot.yml` topic re-renders its bound
   fragment list and proves the complete governed file byte-equal against the
   bound hash (the governed file carries no free block), while an unmanaged
   binding of the adoption-union class is proven by the physical absence of
   the file at the bound path (the class law:
   `docs/conventions/canonical-file-family/binding-class-taxonomy.md`) —
   and, where the license-hub class is bound, the composed tenant file is
   proven to never ignore the protected license family;
5. `.github/CODEOWNERS` is the exact materialization of the canonical template
   with the manifest's values;
6. the canonical tool catalog carries its bound `$schema` identity — asserted
   against the canonical catalog schema identity, never dereferenced — and
   every tool pin in the tenant's tooling module is admitted by the catalog or
   is the home's own verifier tool;
7. where the license-hub family is bound, the license binding values and lock
   exist and decode as JSON documents, and the verifier orchestrates the
   tenant-pinned `license` CLI through the tenant's tooling module: the locked
   template is resolved inside the pinned license-hub module directory, and
   the pinned tool proves pin integrity, drift freedom, and completeness of
   the committed instance fail-closed — the verification semantics live
   exactly once in the license hub and are never re-implemented by the
   verifier;
8. where the manifest binds the conventions family, the tenant's rule-sets
   conventions README is the exact materialization of the canonical
   value-free template with the manifest's values (organization, repository,
   rationale) and the class-derived platform sentence; a class without a
   canonical render fails closed;
9. where the manifest binds the toolchain section, the category binding
   passes the fail-closed proofs of the pinned territory registry: the
   pinned registry instance matches the bound hash and carries the declared
   category, every byte-identity config artifact matches the bound hash
   against both the tenant file and the pinned territory artifact with the
   registry mapping equal to the derived category folder, the delivery-lane
   leaf carries the category's lane invariants and covers every declared
   source root, the workspace document of the derived tool carries every
   governed key of the territory's fortress baseline with an existing catalog
   key, and a composition binding renders through the provenance home's
   digest-pinned contract registry read from the `--provenance-home` checkout
   and proves the tenant file byte-exact against the bound hash (the binding
   form: `docs/conventions/verification/repo-bindings-manifest-form.md`).

The tenant's binding manifest (`repo-bindings.json`) is strictly decoded
against `schemas/repo-bindings/v4/repo-bindings.schema.json`; the home's
published caller hashes follow
`schemas/caller-hashes/v1/caller-hashes.schema.json`; the
`conformance/{positive,negative}/` vectors prove every acceptance and every
rejection of the manifest decoder, and the golden renders under
`conformance/gitignore/` prove every registered gitignore fragment set
against the real home tree. Every schema document carries the
`.schema.json` suffix — the canonical naming convention for schema files.

## The provisioning CLI

`cmd/provision-canonical` is the home's write exposure of the same render
core: it reads the tenant's `repo-bindings.json`, resolves the pinned home
tree (the explicit `--home` flag wins; without it, the home module is
addressed through the tenant tooling module's pinned require identity, fail-
closed, and resolved through the integrity-pinned tooling channel), renders
every bound surface — the byte-identical callers and canonical files, the
composed gitignore governed region with the preserved project block, the
materialized CODEOWNERS, the conventions README where the manifest binds the
family, and, where the manifest binds the toolchain section, the
byte-identity territory config artifacts, the rendered compositions of bound
provenance-home fragment libraries, and the composed workspace document
of the derived tool
document — proves every copied master, territory artifact, and rendered
region against the manifest's recorded hashes fail-closed before any write,
and writes the proven materializations. The composition renders read their
fragment bytes from the operator-bound provenance-home checkouts
(`--provenance-home <name>=<path>`, repeatable; a bound composition home
without the checkout fails closed — the semantics mirror the verifier's).
The territory config artifacts are
copied from the pinned territory tree: the shared pinned-registry proof
resolves the category's artifact mapping, and the territory artifact's hash
must equal the bound hash before the write. The composed workspace
document carries every governed key of the territory's fortress baseline
with the exact baseline value and preserves the tenant's own mapping keys —
the catalog above all; a fresh tenant receives the baseline with an empty
catalog. The territory tree resolution mirrors the verifier's: the explicit
`--territory-home` flag wins; a tenant that binds a toolchain section
without the flag fails closed. The selection is reviewable, versioned
manifest data; the CLI carries no selection flags. `--dry-run` previews the
plan; the mutation requires `--yes` in a non-interactive context or an
explicit confirmation on a terminal. A provisioned tenant passes the
conformance verifier byte for byte — the identity of the two exposures is
proven by the contract tests `TestProvisionedTenantPassesTheConformanceVerifier`
and `TestProvisionedToolchainTenantPassesTheConformanceVerifier` (including
the category proofs). CI never provisions: the required check proves, the
tenant provisions locally at onboarding.

## The contract-test set

`internal/packaging/` carries the one canonical contract-test set. On every
home change it proves: the payloads carry only `on: workflow_call`, every
action reference is a full-length commit SHA with a version comment, the
permission matrix per lane, the absence of forbidden patterns
(`pull_request_target`, workflow-level `GOFLAGS`, `cache: true`), the
exact pinned toolchain provisioning (the fail-closed resolution step reads
the `toolchain` directive of the tenant's `go.mod` and `go-version` installs
exactly that version — never `go-version-file`, no JSON extraction shim) and
the gate job names of the payloads, the callers'
four-shared-line trigger coverage and exact job names, the byte identity
between the home's own callers and the canonical masters, the caller-hashes
record against the recomputed master content, the canonical file family, the
gitignore fragment tree (the registered fragments, the superseded single-core
master's absence, the mark freedom, and the org core's secret-artifact
coverage), the golden renders of every registered fragment set, the
composition invariants (the overlap guard and the pattern-free committed
lockfile policy fragment), the home's own `.gitignore` as the rendered
composition of its bound fragments at its bound pin, the dependabot fragment
tree (the superseded monolith masters' absence and every area fragment's
composition with the core through the renderer's fail-closed policy proofs),
the home's own `.github/dependabot.yml` as the rendered composition of its
bound fragments at its bound pin, the
CODEOWNERS template and its materialization, the conventions README template
(token surface, value freedom, canonical section structure), the schema
conformance, the
conformance vectors, the home's own binding manifest self-consistency, the
home's own `go.mod` toolchain directive, and the absence of legacy artifacts
(`_BAK` files, JSON payload copies in `docs/`).

## Whitebox testing

Every production path carries a direct same-package whitebox test for its
invariants, branches, state transitions, errors, and cleanup paths. The
binding-manifest decoder carries the boundary fuzz lane
(`FuzzDecodeBindings`).
