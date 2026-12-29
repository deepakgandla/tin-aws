package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type rdsDescribeAPI interface {
	DescribeDBInstances(context.Context, *rds.DescribeDBInstancesInput, ...func(*rds.Options)) (*rds.DescribeDBInstancesOutput, error)
}

type rdsInstanceInfo struct {
	Identifier         string     `json:"identifier"`
	Status             string     `json:"status"`
	Engine             string     `json:"engine"`
	EngineVersion      string     `json:"engine_version"`
	InstanceClass      string     `json:"instance_class"`
	Endpoint           string     `json:"endpoint,omitempty"`
	Port               int32      `json:"port,omitempty"`
	AllocatedStorage   int32      `json:"allocated_storage_gib"`
	StorageType        string     `json:"storage_type"`
	MultiAZ            bool       `json:"multi_az"`
	Encrypted          bool       `json:"encrypted"`
	PubliclyAccessible bool       `json:"publicly_accessible"`
	VPCID              string     `json:"vpc_id,omitempty"`
	SecurityGroups     []string   `json:"security_groups,omitempty"`
	ParameterGroups    []string   `json:"parameter_groups,omitempty"`
	CreatedAt          *time.Time `json:"created_at,omitempty"`
}

func newRDSCommand(settings *config.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "rds", Short: "Inspect Amazon RDS resources"}
	cmd.AddCommand(&cobra.Command{
		Use:   "instances",
		Short: "Browse RDS DB instances and inspect their configuration",
		Long:  "Lists DB instances in the selected AWS region. In an interactive terminal, use the arrow keys and Enter to inspect an instance. Requires rds:DescribeDBInstances.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil {
				return err
			}
			if cfg.Region == "" {
				return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")
			}
			client := rds.NewFromConfig(cfg)
			instances, err := listRDSInstances(cmd.Context(), client)
			if err != nil {
				return apperr.Wrap("list RDS DB instances", err)
			}
			if settings.Output == "json" || !isInteractiveTerminal() {
				return renderRDSInstances(cmd, settings.Output, instances)
			}
			program := tea.NewProgram(newRDSBrowserModel(instances), tea.WithAltScreen(), tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.OutOrStdout()))
			_, err = program.Run()
			return err
		},
	})
	return cmd
}

func listRDSInstances(ctx context.Context, client rdsDescribeAPI) ([]rdsInstanceInfo, error) {
	input := &rds.DescribeDBInstancesInput{MaxRecords: aws.Int32(100)}
	instances := make([]rdsInstanceInfo, 0)
	for {
		page, err := client.DescribeDBInstances(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("describe DB instances: %w", err)
		}
		for _, db := range page.DBInstances {
			if db == nil {
				continue
			}
			info := rdsInstanceInfo{
				Identifier: aws.ToString(db.DBInstanceIdentifier),
				Status: aws.ToString(db.DBInstanceStatus),
				Engine: aws.ToString(db.Engine),
				EngineVersion: aws.ToString(db.EngineVersion),
				InstanceClass: aws.ToString(db.DBInstanceClass),
				AllocatedStorage: aws.ToInt32(db.AllocatedStorage),
				StorageType: aws.ToString(db.StorageType),
				MultiAZ: aws.ToBool(db.MultiAZ),
				Encrypted: aws.ToBool(db.StorageEncrypted),
				PubliclyAccessible: aws.ToBool(db.PubliclyAccessible),
				CreatedAt: db.InstanceCreateTime,
			}
			if db.Endpoint != nil {
				info.Endpoint = aws.ToString(db.Endpoint.Address)
				info.Port = aws.ToInt32(db.Endpoint.Port)
			}
			if db.DBSubnetGroup != nil {
				info.VPCID = aws.ToString(db.DBSubnetGroup.VpcId)
			}
			for _, group := range db.VpcSecurityGroups {
				if group != nil && group.VpcSecurityGroupId != nil {
					info.SecurityGroups = append(info.SecurityGroups, aws.ToString(group.VpcSecurityGroupId))
				}
			}
			for _, group := range db.DBParameterGroups {
				if group != nil && group.DBParameterGroupName != nil {
					info.ParameterGroups = append(info.ParameterGroups, aws.ToString(group.DBParameterGroupName))
				}
			}
			instances = append(instances, info)
		}
		if page.Marker == nil || aws.ToString(page.Marker) == "" {
			break
		}
		input.Marker = page.Marker
	}
	return instances, nil
}

func renderRDSInstances(cmd *cobra.Command, format string, instances []rdsInstanceInfo) error {
	if format == "json" {
		return output.JSON(cmd.OutOrStdout(), instances)
	}
	rows := make([][]string, 0, len(instances))
	for _, db := range instances {
		rows = append(rows, []string{db.Identifier, db.Status, db.Engine, db.EngineVersion, db.InstanceClass, fmt.Sprintf("%d GiB", db.AllocatedStorage), yesNo(db.MultiAZ), yesNo(db.Encrypted)})
	}
	return output.Table(cmd.OutOrStdout(), []string{"IDENTIFIER", "STATUS", "ENGINE", "VERSION", "CLASS", "STORAGE", "MULTI-AZ", "ENCRYPTED"}, rows)
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}
