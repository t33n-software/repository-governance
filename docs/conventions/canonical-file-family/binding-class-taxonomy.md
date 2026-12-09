# Binding class taxonomy

This document is the **class law** of the canonical file family: it defines
which binding classes exist, which vocabulary each class carries in
`repo-bindings.json`, and how every current and future `files` topic must be
classified. It is a model-level convention of this area and therefore
ecosystem-neutral and channel-neutral, exactly like the sibling admission law
in [`fragment-catalog-discipline.md`](fragment-catalog-discipline.md). The
decoder in `internal/canonical` implements this taxonomy as its single
validation architecture; the binding schemas project it; no per-topic
invention of binding shapes is lawful.

## Why a class law exists

The `files` family grew topic by topic. Without a declared taxonomy, every
new topic would re-invent its binding shape — a new field name for the same
concept, a new absence story, a new proof path — and the manifest would turn
into a bag of dialects. Homogenizing by making every topic identical fails
too: `lefthook`, `gitattributes`, and `gitignore` are organization mandates
with no lawful absence state, while `dependabot` is content-dependent — a
repository without any official dependency surface has nothing to govern.
Uniform semantics would either allow tenants to switch off mandates (control
erosion) or force empty governed artifacts onto repositories that cannot use
them (declarative lie). The answer is a closed set of **binding classes**:
the mechanism is centralized, the semantics stay honestly distinct, and a new
topic selects a class instead of inventing a format.

## The three classes

### 1. Byte-identity class

- **Members:** `lefthook`, `gitattributes`.
- **Semantics:** the tenant file is the byte-identical copy of the home's
  master; the binding carries `{ "path", "sha256" }` and the verifier proves
  the master hash, the bound hash, and the tenant file hash against each
  other.
- **Absence state:** none, by design. The organization mandates these files;
  a tenant cannot declare them away through the manifest.

### 2. Mandated-fragment class

- **Members:** `gitignore`.
- **Semantics:** the binding carries `{ "path", "fragments", "sha256" }`;
  the governed region composes at bind time from the bound fragment list and
  the tenant file keeps the rendered region as a verbatim prefix above its
  free project block. The fragment list itself is mandatory (core first), so
  the topic can never be switched off — only configured through admitted
  fragments.
- **Absence state:** none. The free project block absorbs tenant-specific
  needs; removing the mandate is not an expressible state.

### 3. Adoption-union class

- **Members:** `dependabot` (the first member; further content-dependent
  topics join by selection, never by invention).
- **Semantics:** the binding takes exactly one of two mutually exclusive
  forms:
  - **Managed form:** `{ "path", "fragments", "sha256" }` — the governed
    file renders from the bound fragment list at the bound home pin and the
    verifier proves the tenant file byte-equal to the render (this surface
    carries no free block, so the hash covers every byte).
  - **Unmanaged form:** `{ "path", "managed": false, "reason" }` — the
    family is declared not applicable to the repository; the verifier then
    proves the **physical absence** of the file at the bound path. A present
    file beside `managed: false` is drift, never a pass.
- **Default:** an omitted `managed` flag declares the managed form. The
  exception is written explicitly; the mandate-shaped normal case is not.
  Existing manifests therefore keep their meaning unchanged.

## Field vocabulary of the adoption-union class

The names below are the class vocabulary. A future adoption-union topic uses
exactly these names; it must not introduce `enabled`, `active`, `present`,
`adopted`, `description`, or any synonym for the same two concepts.

- **`managed` (boolean, optional).** Names the **ownership state of the
  binding**: does the home render, hash, and prove this surface, or does the
  family provably not apply. It is not a feature toggle — `enabled`/`active`
  would imply a tenant switch over governance, which does not exist: the
  tenant declares a derived fact about its content, not a preference about a
  control. It is not a runtime observation either — `present` would name the
  proof result instead of the declaration, and a declarative field must never
  be named after the evidence that checks it. `adopted` collides with the
  fleet registry's adoption-class vocabulary.
- **`reason` (string, required exactly on the unmanaged form).** Names the
  **justification of the exception**: why no official ecosystem applies to
  this repository. It makes the unmanaged declaration falsifiable — the
  verifier surfaces it in the absence finding, and a reviewer can test it
  against the repository's actual manifests. It is forbidden on the managed
  form: a field whose meaning changes with another field's value is a
  polymorphic semantic field, and optional free-text metadata without a proof
  obligation is a shadow declaration on a strictly decoded trust boundary.
  This is the deliberate distinction from `conventions.rationale` elsewhere
  in the manifest: a *rationale* explains a standing selection, a *reason*
  justifies an exception — two concepts, two names, each with its own
  requiredness.
- **Conditional exclusivity.** The unmanaged form forbids `fragments` and
  `sha256` (an unmanaged binding has nothing to compose and nothing to hash);
  the managed form requires both. The decoder and the binding schema enforce
  this in lockstep.

## Capability absence is a declared class, never an empty artifact

The fleet doctrine states capability absence as a named class, never as a
renamed, disabled, or placeholder file. For this family that means: a
repository without any official package-ecosystem surface declares
`managed: false` with a reason and carries **no** governed file. The rejected
alternative — an always-managed binding whose render degenerates to a
skeleton with an empty update list — produces a governed artifact that
provably governs nothing, gives the reason for emptiness no home, and reads
on the platform as "active but contentless". The union plus the physical-
absence proof is the stronger evidence form.

## Law for future `files` topics

1. **Classify before you bind.** Every new `files` topic declares exactly one
   of the three classes in the decoder's topic table, and the class is
   recorded in this document when the topic lands.
2. **The class owns the vocabulary.** A topic never defines new field names
   for class concepts; if a genuinely new concept appears, it enters this
   document first, with its direct-comparison against existing names.
3. **Mandates stay mandates.** Content-independent organizational files are
   byte-identity or mandated-fragment; only topics whose applicability is a
   derivable repository fact join the adoption-union class.
4. **Schema follows the class.** The binding schema's `$defs` project the
   class forms precisely (requiredness stays self-documenting), and the
   contract test proves schema and decoder cannot drift in either direction.

## Boundary

This document owns the class taxonomy and the field vocabulary of the
`files` family. It owns no per-topic fragment content (the fragment trees and
their descriptions own that), no render mechanics detail (the mechanics
documents under `../hosting-platforms/` own it), no admission law for
fragment patterns or catalog lifecycle ([`fragment-catalog-discipline.md`](fragment-catalog-discipline.md)
owns it), and no proof architecture (the verification area owns it). The
decoder comments in `internal/canonical/bindings.go` re-reference this
document instead of restating it.
