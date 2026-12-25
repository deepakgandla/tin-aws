package cli

import (
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/spf13/cobra"
)

type accountInfo struct {
	Account string `json:"account"`
	ARN     string `json:"arn"`
	UserID  string `json:"user_id"`
	Region  string `json:"region"`
}

func newAccountCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "account",
		Short: "Show the AWS identity used by the current credential chain",
		Long:  "Calls the read-only STS GetCallerIdentity API. It does not modify AWS resources.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutput(); err != nil {
				return err
			}
			ctx := cmd.Context()
			cfg, err := loadAWSConfig(ctx)
			if err != nil {
				return fmt.Errorf("load AWS configuration: %w", err)
			}
			result, err := sts.NewFromConfig(cfg).GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
			if err != nil {
				return fmt.Errorf("get caller identity: %w", err)
			}
			info := accountInfo{Account: value(result.Account), ARN: value(result.Arn), UserID: value(result.UserId), Region: cfg.Region}
			if output == "json" {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(info)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "AWS account : %s\nCaller ARN  : %s\nUser ID     : %s\nRegion      : %s\n", info.Account, info.ARN, info.UserID, displayRegion(info.Region))
			return nil
		},
	}
}

func value(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func displayRegion(s string) string {
	if s == "" {
		return "(not configured)"
	}
	return s
}
