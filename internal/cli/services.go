package cli

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

type serviceStatus struct {
	Service string `json:"service"`
	Status  string `json:"status"`
}

var plannedServices = []serviceStatus{
	{Service: "EC2", Status: "planned"},
	{Service: "S3", Status: "planned"},
	{Service: "IAM", Status: "planned"},
	{Service: "VPC", Status: "planned"},
	{Service: "RDS", Status: "planned"},
	{Service: "Lambda", Status: "planned"},
	{Service: "CloudWatch", Status: "planned"},
	{Service: "OpenSearch", Status: "planned"},
	{Service: "MSK", Status: "planned"},
	{Service: "Kinesis", Status: "planned"},
}

func newServicesCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "services",
		Short: "List AWS service modules in the tin roadmap",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateOutput(); err != nil {
				return err
			}
			if output == "json" {
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(plannedServices)
			}
			for _, item := range plannedServices {
				fmt.Fprintf(cmd.OutOrStdout(), "%-14s %s\n", item.Service, item.Status)
			}
			return nil
		},
	}
}
