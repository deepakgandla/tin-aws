package cli

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type ec2ConsoleOutputAPI interface {
	GetConsoleOutput(context.Context, *ec2.GetConsoleOutputInput, ...func(*ec2.Options)) (*ec2.GetConsoleOutputOutput, error)
}

type ec2ConsoleOutputInfo struct {
	InstanceID string     `json:"instance_id"`
	Timestamp  *time.Time `json:"timestamp,omitempty"`
	Output     string     `json:"output"`
	Available  bool       `json:"available"`
}

func newEC2ConsoleOutputCommand(settings *config.Config) *cobra.Command {
	var latest bool
	cmd := &cobra.Command{
		Use: "console-output INSTANCE_ID",
		Short: "Retrieve an EC2 instance's console output for boot troubleshooting",
		Long: "Retrieves the most recent EC2 system console output. The API may return only a limited, periodically refreshed buffer. Requires ec2:GetConsoleOutput.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil { return err }
			if cfg.Region == "" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
			info, err := getEC2ConsoleOutput(cmd.Context(), ec2.NewFromConfig(cfg), args[0], latest)
			if err != nil { return apperr.Wrap("get EC2 console output", err) }
			return renderEC2ConsoleOutput(cmd, settings.Output, info)
		},
	}
	cmd.Flags().BoolVar(&latest, "latest", false, "Request the latest console output buffer")
	return cmd
}

func getEC2ConsoleOutput(ctx context.Context, client ec2ConsoleOutputAPI, instanceID string, latest bool) (ec2ConsoleOutputInfo, error) {
	result, err := client.GetConsoleOutput(ctx, &ec2.GetConsoleOutputInput{InstanceId: aws.String(instanceID), Latest: aws.Bool(latest)})
	if err != nil { return ec2ConsoleOutputInfo{}, fmt.Errorf("get console output: %w", err) }
	info := ec2ConsoleOutputInfo{InstanceID: instanceID, Available: result.Output != nil}
	if result.Timestamp != nil { info.Timestamp = result.Timestamp }
	if result.Output != nil {
		encoded := aws.ToString(result.Output)
		decoded, decodeErr := base64.StdEncoding.DecodeString(encoded)
		if decodeErr == nil { info.Output = string(decoded) } else { info.Output = encoded }
	}
	return info, nil
}

func renderEC2ConsoleOutput(cmd *cobra.Command, format string, info ec2ConsoleOutputInfo) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), info) }
	if info.Timestamp != nil {
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Instance: %s\nTimestamp: %s\n\n", info.InstanceID, info.Timestamp.Format(time.RFC3339)); err != nil { return err }
	} else if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Instance: %s\nTimestamp: unavailable\n\n", info.InstanceID); err != nil { return err }
	if !info.Available { _, err := fmt.Fprintln(cmd.OutOrStdout(), "No console output is currently available."); return err }
	_, err := fmt.Fprint(cmd.OutOrStdout(), info.Output)
	return err
}
