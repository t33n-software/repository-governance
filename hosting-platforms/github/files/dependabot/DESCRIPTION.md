# Dependabot fragment family

The binding form of this topic (managed fragment list versus unmanaged
declaration with its `managed`/`reason` vocabulary) follows the binding class
taxonomy of the canonical file family documented in
`docs/conventions/canonical-file-family/binding-class-taxonomy.md`; this
document carries the dependabot-specific fragment catalog, not the class law.

## Purpose

This directory carries the canonical Dependabot family of the
repository-governance home: the core skeleton fragment, one area fragment per
supported package ecosystem, and concern fragments for durable policy
distinctions inside an ecosystem. A tenant binds an ordered fragment list in
`repo-bindings.json`; the provisioning CLI renders the complete governed
`.github/dependabot.yml` from the pinned home tree and the conformance
verifier re-renders and proves it byte-exact. The governed file has no free
project block, so the recorded hash covers every byte of it.

## Supported package ecosystems (official reality)

Dependabot only updates dependency manifests of the package ecosystems GitHub
officially supports. The authoritative, versioned inventory lives at:

<https://docs.github.com/en/code-security/reference/supply-chain-security/supported-ecosystems-and-repositories>

Surveyed on 2026-12-06, the official `package-ecosystem` YAML values are:

`apm`, `bazel`, `bun`, `bundler`, `cargo`, `composer`, `conda`, `deno`,
`devcontainers`, `docker`, `docker-compose`, `dotnet-sdk`, `elm`,
`gitsubmodule`, `github-actions`, `gomod`, `gradle`, `helm`, `julia`, `maven`,
`mix`, `nix`, `npm`, `nuget`, `opentofu`, `pip`, `pre-commit`, `pub`,
`rust-toolchain`, `sbt`, `swift`, `terraform`, `uv`, `vcpkg`, `yarn`.

Mapping notes carried by the same official page: `pipenv` and `poetry` use the
`pip` value; `yarn` uses the `npm` value; several ecosystems support version
updates only or security updates only, with their own limits.

## Fleet mapping

The family carries one area fragment for every official `package-ecosystem`
value. A tenant binds the subset whose manifests physically exist in it, read
as a derived fact — never a guess:

| Ecosystem value | Fragment | Manifest surface it updates |
|---|---|---|
| (document skeleton) | `core.dependabot.yml` | every tenant that declares the family managed |
| `github-actions` | `github-actions/core.dependabot.yml` | workflow `uses:` pins — platform-level, not a language |
| `gomod` root | `gomod/core.dependabot.yml` | root `go.mod` |
| `gomod /tools` | `gomod/tools.dependabot.yml` (concern) | tooling module below `/tools` |
| `npm` | `npm/core.dependabot.yml` | root package manifest; also carries pnpm and yarn |
| `pip` | `pip/core.dependabot.yml` | Python requirements; also carries pipenv and poetry |
| `apm` | `apm/core.dependabot.yml` | Atom package manifest |
| `bazel` | `bazel/core.dependabot.yml` | `MODULE.bazel` / `WORKSPACE` |
| `bun` | `bun/core.dependabot.yml` | Bun lockfile manifests (distinct from `npm`) |
| `bundler` | `bundler/core.dependabot.yml` | `Gemfile` with `Gemfile.lock` |
| `cargo` | `cargo/core.dependabot.yml` | `Cargo.toml` with `Cargo.lock` |
| `composer` | `composer/core.dependabot.yml` | `composer.json` with `composer.lock` |
| `conda` | `conda/core.dependabot.yml` | `environment.yml` |
| `deno` | `deno/core.dependabot.yml` | `deno.json` with `deno.lock` (distinct from `npm`) |
| `devcontainers` | `devcontainers/core.dependabot.yml` | `devcontainer.json` below `/.devcontainer` — the only fragment whose entry does not scan the repository root |
| `docker` | `docker/core.dependabot.yml` | `FROM` image references in Dockerfiles |
| `docker-compose` | `docker-compose/core.dependabot.yml` | image references in compose files |
| `dotnet-sdk` | `dotnet-sdk/core.dependabot.yml` | SDK version in `global.json` |
| `elm` | `elm/core.dependabot.yml` | `elm.json` |
| `gitsubmodule` | `gitsubmodule/core.dependabot.yml` | submodule pins registered in `.gitmodules` |
| `gradle` | `gradle/core.dependabot.yml` | Gradle build and version-catalog manifests |
| `helm` | `helm/core.dependabot.yml` | chart dependencies in `Chart.yaml` |
| `julia` | `julia/core.dependabot.yml` | `Project.toml` |
| `maven` | `maven/core.dependabot.yml` | `pom.xml` coordinates |
| `mix` | `mix/core.dependabot.yml` | `mix.exs` |
| `nix` | `nix/core.dependabot.yml` | `flake.nix` and Nix expressions |
| `nuget` | `nuget/core.dependabot.yml` | .NET package references |
| `opentofu` | `opentofu/core.dependabot.yml` | OpenTofu modules and providers (distinct from `terraform`) |
| `pre-commit` | `pre-commit/core.dependabot.yml` | hook revisions in `.pre-commit-config.yaml` |
| `pub` | `pub/core.dependabot.yml` | `pubspec.yaml` |
| `rust-toolchain` | `rust-toolchain/core.dependabot.yml` | toolchain pin in `rust-toolchain.toml` (distinct from `cargo`) |
| `sbt` | `sbt/core.dependabot.yml` | Scala sbt manifests |
| `swift` | `swift/core.dependabot.yml` | `Package.swift` |
| `terraform` | `terraform/core.dependabot.yml` | Terraform modules and providers |
| `uv` | `uv/core.dependabot.yml` | `uv.lock` with `pyproject.toml` (distinct from `pip`) |
| `vcpkg` | `vcpkg/core.dependabot.yml` | `vcpkg.json` |

`yarn` carries no own fragment because the official contract maps it to the
`npm` value; the same holds for `pnpm`. The catalog is complete for the surveyed
official value set. New official ecosystems join through their own area
fragment when the upstream inventory grows. Adding a fragment is an addition,
never a substitution: the family is a capability catalog, and an adoption
default never removes a row.

## Laws

- `github-actions` is a platform-level ecosystem: it updates the `uses:` pins of
  workflow files and applies to every repository that carries actions,
  whatever programming language its code speaks.
- A programming language is not an ecosystem. `shell` does not exist as a
  `package-ecosystem` value and no substitute exists for one: a scripting
  repository binds `github-actions` plus the ecosystems of the manifests it
  actually carries (a tooling module, for example) and nothing else.
- The ecosystem set of a tenant is a derived fact, read from the manifest files
  that physically exist in the repository and from the workflow directory; the
  manifest of bindings never declares a language to justify a fragment, and no
  fleet code invents one.
- A repository with no supported manifest surface and no workflow files has
  nothing Dependabot can update. That tenant declares the family **unmanaged**
  in `repo-bindings.json` together with the reason, and carries no
  `.github/dependabot.yml` at all. The verifier proves the physical absence of
  the file fail-closed, so the state is auditable instead of silent.
- No governed file ever carries an update entry for an ecosystem whose manifest
  does not exist in the repository: an entry that cannot resolve is drift, not
  protection.
