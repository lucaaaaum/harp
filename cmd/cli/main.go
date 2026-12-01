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
	if err := fang.Execute(context.Background(), cmd); err != nil {
		panic(err)
	}
}

type Solution struct {
	version string
}
