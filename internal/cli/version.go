package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

const version = "0.10.0"

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print tin-aws version information",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "tin-aws version %s\n", version)
		},
	}
}
