package cli

import (
	"log/slog"

	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/logging"
	"github.com/spf13/cobra"
)

func Execute() error {
	return newRootCommand().Execute()
}

func newRootCommand() *cobra.Command {
	cfg := config.Default()
	cmd := &cobra.Command{
		Use:           "tin-aws",
		Short:         "The open-source engineering toolkit for AWS",
		Long:          "tin-aws helps AWS engineers discover, analyze, troubleshoot and optimize AWS environments.",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if err := cfg.Validate(); err != nil {
				return err
			}
			slog.SetDefault(logging.New(cmd.ErrOrStderr(), cfg.LogLevel))
			return nil
		},
	}
	cmd.PersistentFlags().StringVar(&cfg.Profile, "profile", "", "AWS named profile (defaults to the AWS SDK credential chain)")
	cmd.PersistentFlags().StringVar(&cfg.Region, "region", "", "AWS region (defaults to the AWS SDK/configuration chain)")
	cmd.PersistentFlags().StringVarP(&cfg.Output, "output", "o", cfg.Output, "Output format: table or json")
	cmd.PersistentFlags().StringVar(&cfg.LogLevel, "log-level", cfg.LogLevel, "Log level: debug, info, warn, or error")

	cmd.AddCommand(newVersionCommand())
	cmd.AddCommand(newAccountCommand(&cfg))
	cmd.AddCommand(newServicesCommand(&cfg))
	cmd.AddCommand(newDoctorCommand(&cfg))
	cmd.AddCommand(newEC2Command(&cfg))
	cmd.AddCommand(newS3Command(&cfg))
	cmd.AddCommand(newRDSCommand(&cfg))
	cmd.AddCommand(newCloudWatchCommand(&cfg))
	return cmd
}
