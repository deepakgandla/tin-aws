package cli

import (
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type accountInfo struct {
	Account string `json:"account"`
	ARN     string `json:"arn"`
	UserID  string `json:"user_id"`
	Region  string `json:"region"`
}

func newAccountCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "account",
		Short: "Show the AWS identity used by the current credential chain",
		Long:  "Calls the read-only STS GetCallerIdentity API. It does not modify AWS resources.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			cfg, err := loadAWSConfig(ctx, *settings)
			if err != nil { return err }
			result, err := sts.NewFromConfig(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
			if err != nil { return fmt.Errorf("get caller identity: %w", err) }
			info := accountInfo{Account: value(result.Account), ARN: value(result.Arn), UserID: value(result.UserId), Region: cfg.Region}
			if settings.Output == "json" { return output.JSON(cmd.OutOrStdout(), info) }
			return output.Table(cmd.OutOrStdout(),
				[]string{"FIELD", "VALUE"},
				[][]string{{"AWS account", info.Account}, {"Caller ARN", info.ARN}, {"User ID", info.UserID}, {"Region", displayRegion(info.Region)}},
			)
		},
	}
}

func value(s *string) string {
	if s == nil { return "" }
	return *s
}

func displayRegion(s string) string {
	if s == "" { return "(not configured)" }
	return s
}
