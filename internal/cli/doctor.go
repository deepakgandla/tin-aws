package cli

import (
	"fmt"
	"runtime"

	"github.com/aws/aws-sdk-go-v2/service/sts"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type doctorCheck struct {
	Check  string `json:"check"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

func newDoctorCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check the local tin-aws and AWS CLI environment",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			checks := []doctorCheck{
				{Check: "tin-aws version", Status: "ok", Detail: version},
				{Check: "Go runtime", Status: "ok", Detail: runtime.Version()},
			}
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil {
				checks = append(checks, doctorCheck{Check: "AWS config", Status: "failed", Detail: err.Error()})
				if writeErr := renderDoctor(cmd, settings.Output, checks); writeErr != nil {
					return fmt.Errorf("%w (also failed to write diagnostics: %v)", err, writeErr)
				}
				return err
			}
			checks = append(checks, doctorCheck{Check: "AWS region", Status: "ok", Detail: displayRegion(cfg.Region)})
			_, err = sts.NewFromConfig(cfg).GetCallerIdentity(cmd.Context(), &sts.GetCallerIdentityInput{})
			if err != nil {
				checks = append(checks, doctorCheck{Check: "AWS auth", Status: "failed", Detail: err.Error()})
				if writeErr := renderDoctor(cmd, settings.Output, checks); writeErr != nil {
					return fmt.Errorf("%w (also failed to write diagnostics: %v)", err, writeErr)
				}
				return fmt.Errorf("AWS credentials or STS access check failed: %w", err)
			}
			checks = append(checks, doctorCheck{Check: "AWS auth", Status: "ok", Detail: "STS GetCallerIdentity"})
			return renderDoctor(cmd, settings.Output, checks)
		},
	}
}

func renderDoctor(cmd *cobra.Command, format string, checks []doctorCheck) error {
	if format == "json" {
		return output.JSON(cmd.OutOrStdout(), checks)
	}
	rows := make([][]string, 0, len(checks))
	for _, check := range checks {
		rows = append(rows, []string{check.Check, check.Status, check.Detail})
	}
	return output.Table(cmd.OutOrStdout(), []string{"CHECK", "STATUS", "DETAIL"}, rows)
}
