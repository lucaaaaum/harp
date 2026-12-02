# AGENTS.md

Guidance for AI coding agents (Claude Code, etc.) working in this repository.

## What harp is

harp ("the csharp improver") is a Go CLI that wraps the `dotnet` CLI. It has two goals:

1. **Better output**: reformat/prettify the logs produced by `dotnet` commands.
2. **(Core goal) A Go-style project layout for C#**: replace `.sln`, `.csproj`, `global.json`, `Directory.*.props` etc. with a single `harp.yaml` at the repo root.

### The C# project model harp implements

- **One `harp.yaml` at the root** is the only config file. It declares the .NET SDK version, NuGet dependencies and their versions, and any other solution/csproj-level settings. It is the analogue of `go.mod` (plus what a `.sln` would hold).
- **Only `.cs` files in the source tree**, no per-project files, just like a Go module has only `.go` files below `go.mod`.
- **Every directory containing `.cs` files is its own assembly**, the way every Go directory is its own package. Inter-assembly references are derived from the code, not declared by hand.
- **Namespaces are inferred from the file path** (like Go package import paths), not taken from what the source happens to declare. See "Design decisions" below for the transform rules.
- **Conventional layout is C#-style `src/` and `test/`**, not Go's `cmd/`/`internal/`. Use that in examples, fixtures and docs.
- **Mechanism**: harp generates the real `.csproj`/`.sln` files (gitignored, never edited by users) and then invokes the real `dotnet` CLI on them. The user never sees or maintains MSBuild files.

When adding features, keep this model intact: users should never need to author MSBuild/solution files, and anything configurable belongs in `harp.yaml`.

### Design decisions

Agreed with the project owner. Don't reopen these without asking. Guiding principle: **opinionated sane defaults, everything overridable in `harp.yaml`**, and overrides are keyed by **gitignore-style globs** (anchored with a leading `/`, `**` for any depth). Not regex.

- **Module name**: a plain `name` field in `harp.yaml` is the root namespace prefix (`name: MyApp` → `src/Orders` = `MyApp.Orders`).
- **Namespace transforms**: declarative operations (strip a leading segment, add a suffix), not regex replace. Defaults: `src/` and `test/` are stripped; test assemblies get the `.Tests` suffix (`test/Orders` → `MyApp.Orders.Tests`). The suffix is configurable. Two directories resolving to the same assembly name is an error.
- **Namespace enforcement**: each generated `.csproj` sets `RootNamespace` to the inferred namespace. Since no assembly has subfolders, every file must be exactly in that namespace. Built-in rule IDE0130 is configured as an **error**: a mismatch fails `harp build`. (Command-line builds also need `RootNamespace` and `ProjectDir` exposed as `CompilerVisibleProperty`.) `harp fix` applies the fix via `dotnet format style --diagnostics IDE0130`. harp never touches editor config (`.vscode/`, `.idea/`): the README documents how to enable fix-on-save per IDE.
- **Generated project location**: prototype layout A first: everything in a gitignored `.harp/` (`.harp/harp.sln`, `.csproj` files including sources as linked files). Validate against Rider, VS and VS Code: new files must appear, and IDE0130/Rider's `CheckNamespace` must resolve namespaces correctly for linked files. If A fails, fall back to layout B: gitignored `.csproj`/`.sln` next to the sources, with `bin/`/`obj/` redirected into `.harp/`. Keep the location an internal detail so switching is invisible to users.
- **Executables vs libraries**: a directory containing `Program.cs` is an `Exe`, everything else a `Library`. That convention can be renamed or turned off in `harp.yaml`, and explicit globs there mark executables (explicit wins).
- **SDK** (`Microsoft.NET.Sdk`, `.Web`, `.Worker`, …): inferred from the code, since the Web SDK's implicit usings mean a web app may have no `using Microsoft.AspNetCore…` at all. An executable that builds a `WebApplication` and calls `Run` on it is `Sdk.Web`. A glob override in `harp.yaml` always wins.
- **Assembly references**: inferred from `using` directives matched against inferred namespaces. Circular references are a build error showing the cycle. Relative usings / language extensions are deferred to a possible "harp 2.0".
- **Nested directories** are separate assemblies (`src/Orders/Models/` ≠ `src/Orders/`). This trade-off is intended.
- **Tests**: everything under `test/` is a test assembly. Test framework defaults to **xUnit** (harp manages the framework, adapter and `Microsoft.NET.Test.Sdk` versions). `harp.yaml` sets the default framework with per-glob overrides. Each `X.Tests` automatically gets `InternalsVisibleTo` from `X`.
- **Per-directory build settings** (Nullable, LangVersion, warnings-as-errors, target framework): defaults in `harp.yaml` with per-glob overrides.
- **No lock file**: NuGet versions pinned in `harp.yaml` are enough.

### Open questions

- **Files other than `.cs`** (`appsettings.json`, `.resx`, embedded resources, `wwwroot/`, `.razor`): how they're declared and included. Needs research.
- **`harp.yaml` schema**: the owner will define it as a single Go struct. Derive docs and examples from that struct instead of inventing keys.

## Repository status

Very early: the only code is `cmd/cli/main.go`, a cobra root command (`harp`) run through `charm.land/fang/v2`, with a placeholder `build` subcommand that only logs. Logging uses `charm.land/log/v2`.

The Go side follows the same philosophy harp brings to C#: one module (`harp`, see `go.mod`) at the root and Go packages as directories.

## Code comments

Don't write code comments. Allowed only in rare cases, when the repository itself (code, names, tests, commit history, this file) cannot explain **why** something is done a certain way. Never write a comment describing **how** or **what** the code does: that is an anti-pattern. Make the code say it through naming and structure instead. This applies to Go, C# examples/fixtures and any other code in the repo.

## Development environment

- Tooling comes from the Nix flake (`flake.nix`): Go 1.27, gopls, gotools, staticcheck (`go-tools`), and a `dotnet-sdk` for testing harp against real .NET builds. Enter with `nix develop` (or direnv, which picks up `.envrc`).
- Dependencies are **vendored** (`vendor/` is committed). After changing imports, run `go mod tidy && go mod vendor` and commit the `vendor/` changes. Never edit files under `vendor/`, and leave it out of searches and reviews.

## Commands

```sh
go build ./...                 # build everything
go run ./cmd/cli <subcommand>  # run the CLI, e.g. `go run ./cmd/cli build`
go build -o harp ./cmd/cli     # produce the harp binary
go test ./...                  # run all tests (none exist yet)
go test ./path/to/pkg -run '^TestName$'   # run a single test
go vet ./... && staticcheck ./...         # lint
go fmt ./...                              # format (skips vendor/)
```
