package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	profile string
	region  string
	output  string
)

func Execute() error {
	return newRootCommand().Execute()
}

func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "tin",
		Short:         "The open-source engineering toolkit for AWS",
		Long:          "tin-aws helps AWS engineers discover, analyze, troubleshoot and optimize AWS environments.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.PersistentFlags().StringVar(&profile, "profile", "", "AWS named profile (defaults to the AWS SDK credential chain)")
	cmd.PersistentFlags().StringVar(&region, "region", "", "AWS region (defaults to the AWS SDK/configuration chain)")
	cmd.PersistentFlags().StringVarP(&output, "output", "o", "table", "Output format: table or json")

	cmd.AddCommand(newVersionCommand())
	cmd.AddCommand(newAccountCommand())
	cmd.AddCommand(newServicesCommand())
	cmd.AddCommand(newDoctorCommand())
	return cmd
}

func validateOutput() error {
	if output != "table" && output != "json" {
		return fmt.Errorf("unsupported output format %q (use table or json)", output)
	}
	return nil
}
