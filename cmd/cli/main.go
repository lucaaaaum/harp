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

	var config Config
	if err := yaml.NewDecoder(file).Decode(&config); err != nil {
		return fmt.Errorf("failed to decode config file: %w", err)
	}

	log.Infof("Building %s with .NET %s", config.Name, config.SdkVersion)

	log.Infof("Build process completed successfully.")

	return nil
}

func main() {
	buildCmd.Flags().StringP(ConfigFlag, ConfigFlagShort, "harp.yaml", "Path to the harp config file")
	rootCmd.AddCommand(buildCmd)

	if err := fang.Execute(context.Background(), rootCmd); err != nil {
		os.Exit(1)
	}
}

type Config struct {
	Name       string `yaml:"name"`
	SdkVersion string `yaml:"sdk-version"`
}
