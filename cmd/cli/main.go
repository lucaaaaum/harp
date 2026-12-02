package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/template"

	"charm.land/fang/v2"
	"charm.land/log/v2"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var rootCmd = &cobra.Command{
	Use:   "harp",
	Short: "harp, the csharp improver",
}

const (
	ConfigFlag      = "config"
	ConfigFlagShort = "c"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "build the project",
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := cmd.Flags().GetString(ConfigFlag)
		if err != nil {
			return fmt.Errorf("failed to get config flag: %w", err)
		}

		return build(path)
	},
}

func build(configPath string) error {
	file, err := os.Open(configPath)
	if err != nil {
		return fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	config := DefaultConfig()
	if err := yaml.NewDecoder(file).Decode(&config); err != nil {
		return fmt.Errorf("failed to decode config file: %w", err)
	}

	log.Infof("Building %s with .NET %s", config.Name, config.SdkVersion)

	targetDir := filepath.Dir(configPath)

	err = os.Mkdir(filepath.Join(targetDir, ".harp"), 0755)
	if err != nil && !os.IsExist(err) {
		return fmt.Errorf("failed to create .harp directory: %w", err)
	}

	err = generateCsprojFiles(targetDir, config.ExcludedPaths, config.SkippedPaths)
	if err != nil {
		return fmt.Errorf("failed to generate .csproj files: %w", err)
	}

	log.Infof("Build process completed successfully.")

	return nil
}

func generateCsprojFiles(root string, excludedPaths, skippedPaths []string) error {
	queue := []string{root}
	for len(queue) > 0 {
		dir := queue[0]
		queue = queue[1:]

		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("failed to read directory %s: %w", dir, err)
		}

		relDir, err := filepath.Rel(root, dir)
		if err != nil {
			return fmt.Errorf("failed to resolve %s relative to %s: %w", dir, root, err)
		}

		hasCs := false
		for _, entry := range entries {
			path := filepath.Join(dir, entry.Name())
			rel := filepath.Join(relDir, entry.Name())

			if rel == harpDir {
				continue
			}

			if isExcluded(rel, excludedPaths) {
				log.Infof("Excluding path: %s", rel)
				continue
			}

			if entry.IsDir() {
				queue = append(queue, path)
				continue
			}

			if filepath.Ext(path) != ".cs" {
				log.Infof("Skipping non-C# file: %s", path)
				continue
			}

			hasCs = true
		}

		if hasCs {
			if err := writeCsproj(root, dir, createAssemblyName(relDir, skippedPaths)); err != nil {
				return fmt.Errorf("failed to write .csproj for %s: %w", relDir, err)
			}
		}
	}
	return nil
}

const harpDir = ".harp"

func isExcluded(rel string, excludedPaths []string) bool {
	return slices.Contains(excludedPaths, rel) || slices.Contains(excludedPaths, filepath.Base(rel))
}

func createAssemblyName(dir string, skippedPaths []string) string {
	separator := os.PathSeparator
	pathComponents := strings.Split(dir, string(separator))
	var parts []string
	for _, component := range pathComponents {
		if !slices.Contains(skippedPaths, component) {
			parts = append(parts, component)
		}
	}
	return strings.Join(parts, ".")
}

var csprojTemplate = template.Must(template.New("csproj").Parse(`<Project Sdk="{{.Sdk}}">
  <PropertyGroup>
    <OutputType>{{.OutputType}}</OutputType>
    <TargetFramework>{{.TargetFramework}}</TargetFramework>
    <AssemblyName>{{.AssemblyName}}</AssemblyName>
    <RootNamespace>{{.AssemblyName}}</RootNamespace>
    <ImplicitUsings>enable</ImplicitUsings>
    <Nullable>enable</Nullable>
    <EnableDefaultCompileItems>false</EnableDefaultCompileItems>
  </PropertyGroup>
  <ItemGroup>
    <Compile Include="{{.SourceDir}}/*.cs" />
  </ItemGroup>
</Project>
`))

type csproj struct {
	Sdk             string
	OutputType      string
	TargetFramework string
	AssemblyName    string
	SourceDir       string
}

func writeCsproj(root, srcDir, assemblyName string) error {
	rel, err := filepath.Rel(root, srcDir)
	if err != nil {
		return err
	}
	outDir := filepath.Join(root, harpDir, rel)
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	sourceDir, err := filepath.Rel(outDir, srcDir)
	if err != nil {
		return err
	}

	f, err := os.Create(filepath.Join(outDir, assemblyName+".csproj"))
	if err != nil {
		return err
	}
	defer f.Close()

	return csprojTemplate.Execute(f, csproj{
		Sdk:             "Microsoft.NET.Sdk",
		OutputType:      "Library",
		TargetFramework: "net8.0",
		AssemblyName:    assemblyName,
		SourceDir:       filepath.ToSlash(sourceDir),
	})
}

func main() {
	buildCmd.Flags().StringP(ConfigFlag, ConfigFlagShort, "harp.yaml", "Path to the harp config file")
	rootCmd.AddCommand(buildCmd)

	if err := fang.Execute(context.Background(), rootCmd); err != nil {
		os.Exit(1)
	}
}

type Config struct {
	Name          string   `yaml:"name"`
	SdkVersion    string   `yaml:"sdk-version"`
	ExcludedPaths []string `yaml:"excluded-paths"`
	SkippedPaths  []string `yaml:"skipped-paths"`
	SuffixedPaths []string `yaml:"suffixed-paths"`
}

func DefaultConfig() Config {
	return Config{
		Name:          "HelloWorld",
		SdkVersion:    "8.0.100",
		ExcludedPaths: []string{"bin", "obj", ".git"},
		SkippedPaths:  []string{"src"},
		SuffixedPaths: []string{"tests"},
	}
}
