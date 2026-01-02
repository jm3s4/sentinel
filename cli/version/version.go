package version

import (
	"context"
	"fmt"

	"github.com/ju4n97/sentinel/internal/version"
	"github.com/urfave/cli/v3"
)

// Command exports the version command.
var Command = &cli.Command{
	Name:  "version",
	Usage: "Show detailed version information",
	Action: func(ctx context.Context, cmd *cli.Command) error {
		fmt.Println(version.String())

		return nil
	},
}
