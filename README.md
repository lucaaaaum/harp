# harp

**harp, the csharp improver.** A wrapper around the `dotnet` CLI that gives C# projects a Go-style layout and nicer build output.

> ⚠️ Early work in progress. Nothing described below is implemented yet beyond a CLI skeleton.

## Why

A typical .NET repository has a `.sln` that imports `.csproj` files, which in turn reference each other and pin package versions, plus `global.json`, `Directory.Build.props`, `Directory.Packages.props`... Keeping all of that in sync is tedious and noisy.

Go solved this with one `go.mod` at the root and plain source files everywhere else. harp brings that model to C#.

## The model

```
my-app/
├── harp.yaml                  # the only config file
├── src/
│   ├── Api/
│   │   └── Program.cs         # MyApp.Api (executable)
│   └── Orders/
│       ├── Order.cs           # MyApp.Orders
│       └── OrderService.cs
└── test/
    └── Orders/
        └── OrderServiceTests.cs   # MyApp.Orders.Tests
```

- **One `harp.yaml` at the root** declares the .NET SDK version, NuGet dependencies and their versions, and any other solution/project-level settings. It replaces the `.sln`, every `.csproj`, `global.json` and `Directory.*.props`.
- **Only `.cs` files in the tree.** No project files anywhere else.
- **Every directory is an assembly**, just like every directory in Go is a package.
- **Namespaces are inferred from the path**, prefixed by the `name` in `harp.yaml` (`MyApp` above). By default `src/` and `test/` are dropped and test assemblies get a `.Tests` suffix, all configurable. A file whose declared namespace doesn't match its path fails the build; `harp fix` corrects it.
- **Sane defaults, all overridable.** A directory with `Program.cs` is an executable, everything under `test/` is an xUnit test project that can see the internals of the code it tests, and `harp.yaml` overrides any of it per path using gitignore-style globs.

Under the hood, harp generates the `.csproj`/`.sln` files `dotnet` needs (gitignored) and runs the real `dotnet` CLI against them. You never write or commit MSBuild files.

harp also reformats `dotnet`'s output into readable logs.

## Usage

```sh
harp build
```

## Development

The dev environment (Go, gopls, staticcheck, .NET SDK) is provided by the Nix flake:

```sh
nix develop          # or let direnv load it
go run ./cmd/cli build
go build -o harp ./cmd/cli
go test ./...
```

Dependencies are vendored. After changing imports, run `go mod tidy && go mod vendor`.

## License

See [LICENSE](LICENSE).
