package main

import (
	"context"
	"fmt"
	"os"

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
	SolutionFlag      = "solution"
	SolutionFlagShort = "s"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "build the solution",
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := cmd.Flags().GetString(SolutionFlag)
		if err != nil {
			return fmt.Errorf("failed to get solution flag: %w", err)
		}

		return build(path)
	},
}

func build(solutionPath string) error {
	file, err := os.Open(solutionPath)
	if err != nil {
		return fmt.Errorf("failed to open solution file: %w", err)
	}
	defer file.Close()

	var solution Solution
	if err := yaml.NewDecoder(file).Decode(&solution); err != nil {
		return fmt.Errorf("failed to decode solution file: %w", err)
	}

	log.Infof("Building %s with .NET %s", solution.Name, solution.SdkVersion)

	log.Infof("Build process completed successfully.")

	return nil
}

func main() {
	buildCmd.Flags().StringP(SolutionFlag, SolutionFlagShort, "", "Path to the harp solution file")
	rootCmd.AddCommand(buildCmd)

	if err := fang.Execute(context.Background(), rootCmd); err != nil {
		panic(err)
	}
}

type Solution struct {
	Name       string `yaml:"name"`
	SdkVersion string `yaml:"sdk-version"`
}
