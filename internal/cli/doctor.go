package cli

import (
	"context"
	"fmt"
	"runtime"

	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/spf13/cobra"
)

func newDoctorCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check the local tin and AWS CLI environment",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintf(cmd.OutOrStdout(), "tin version : %s\nGo runtime  : %s\n", version, runtime.Version())
			cfg, err := loadAWSConfig(context.Background())
			if err != nil {
				fmt.Fprintln(cmd.OutOrStdout(), "AWS config  : FAILED")
				return fmt.Errorf("load AWS configuration: %w", err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "AWS region  : %s\n", displayRegion(cfg.Region))
			_, err = sts.NewFromConfig(cfg).GetCallerIdentity(cmd.Context(), &sts.GetCallerIdentityInput{})
			if err != nil {
				fmt.Fprintln(cmd.OutOrStdout(), "AWS auth    : FAILED")
				return fmt.Errorf("AWS credentials or STS access check failed: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "AWS auth    : OK (STS GetCallerIdentity)")
			return nil
		},
	}
}
