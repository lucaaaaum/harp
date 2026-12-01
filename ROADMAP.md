# Roadmap

## Configuration

### harp.yaml

- [ ] `harp.yaml` schema as a single Go struct, with docs and examples derived from it.
- [ ] Loading and validating `harp.yaml` from the repo root, with errors that point at the offending key.
- [ ] `name` field as the root namespace prefix.
- [ ] .NET SDK version, replacing `global.json`.
- [ ] NuGet dependencies and their pinned versions.
- [ ] Gitignore-style glob overrides, the single mechanism every per-path setting goes through.

### Build settings

- [ ] Defaults for Nullable, LangVersion, warnings-as-errors and target framework, overridable per glob.

## Project model

### Namespaces

- [ ] Namespace inference from the directory path, prefixed by `name`.
- [ ] Declarative transforms: strip a leading segment, add a suffix. Defaults strip `src/` and `test/`.
- [ ] Error when two directories resolve to the same assembly name.
- [ ] Error when a file's declared namespace doesn't match its path (IDE0130 as an error, with `RootNamespace` and `ProjectDir` visible to the compiler).

### Assemblies

- [ ] One assembly per directory containing `.cs` files.
- [ ] `Program.cs` marks an executable, with the convention renamable or disabled in `harp.yaml`.
- [ ] Explicit executable globs in `harp.yaml` that win over the convention.
- [ ] SDK inferred from the code (`using Microsoft.AspNetCore…` → `Sdk.Web`), with a glob override that wins.

### References

- [ ] Assembly references inferred from `using` directives matched against inferred namespaces.
- [ ] Circular references reported as an error that shows the cycle.

### Tests

- [ ] Everything under `test/` is a test assembly with the `.Tests` suffix, configurable.
- [ ] xUnit by default, with harp managing the framework, adapter and `Microsoft.NET.Test.Sdk` versions.
- [ ] Default test framework in `harp.yaml`, overridable per glob.
- [ ] `InternalsVisibleTo` from each `X` to its `X.Tests`.

### Non-`.cs` files

- [ ] Research how `appsettings.json`, `.resx`, embedded resources, `wwwroot/` and `.razor` get declared and included.

## Generation

- [ ] Prototype layout A: `.harp/harp.sln` and `.csproj` files with sources included as linked files.
- [ ] Validate layout A in Rider, Visual Studio and VS Code: new files show up, and namespace checks resolve correctly for linked files.
- [ ] Fall back to layout B (gitignored `.csproj`/`.sln` next to the sources, `bin/`/`obj/` redirected into `.harp/`) if A fails.
- [ ] Regenerate only when `harp.yaml` or the directory tree changed.

## Commands

- [x] CLI skeleton on cobra and fang.
- [ ] `harp build` running `dotnet build` on the generated solution.
- [ ] `harp test`.
- [ ] `harp run` for a given executable directory.
- [ ] `harp fix` running `dotnet format style --diagnostics IDE0130`.

## Output

- [ ] Parse `dotnet` output and render errors, warnings and test results as readable logs.
- [ ] Map paths in diagnostics from generated files back to the user's sources.

## IDE support

- [ ] README section on enabling fix-on-save per IDE (VS Code `editor.codeActionsOnSave`, Rider cleanup on save, VS Code Cleanup on save).
- [ ] README section on pointing VS Code at the generated solution with `dotnet.defaultSolution`, if it isn't found on its own.

## Platform

### Tests

- [ ] Fixture repositories under `testdata/` using the `src/`/`test/` layout, built end to end against the real `dotnet`.

### Distribution

- [ ] Nix package for harp in the flake.

## Later

- [ ] harp 2.0: language extensions such as relative usings, so namespaces and usings don't need fixing at all.
