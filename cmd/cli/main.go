package main

import (
	"context"

	"charm.land/fang/v2"
	"charm.land/log/v2"
	"github.com/spf13/cobra"
)

func main() {
	cmd := &cobra.Command{
		Use:   "harp",
		Short: "harp, the csharp improver",
	}

	buildCmd := &cobra.Command{
		Use:   "build",
		Short: "build the solution",
		Run: func(cmd *cobra.Command, args []string) {
			solution := &Solution{
				version: "1.0.0",
			}
			log.Infof("Building solution version %s", solution.version)
		},
	}

	cmd.AddCommand(buildCmd)

	if err := fang.Execute(context.Background(), cmd); err != nil {
		panic(err)
	}
}

type Solution struct {
	version string
}
