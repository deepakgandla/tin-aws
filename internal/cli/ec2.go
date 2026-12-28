package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type ec2DescribeInstancesAPI interface {
	DescribeInstances(context.Context, *ec2.DescribeInstancesInput, ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error)
}

type ec2InstanceInfo struct {
	InstanceID        string     `json:"instance_id"`
	Name              string     `json:"name"`
	State             string     `json:"state"`
	InstanceType      string     `json:"instance_type"`
	AvailabilityZone  string     `json:"availability_zone"`
	PrivateIP         string     `json:"private_ip"`
	PublicIP          string     `json:"public_ip"`
	LaunchTime        *time.Time `json:"launch_time,omitempty"`
}

func newEC2Command(settings *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ec2",
		Short: "Inspect Amazon EC2 resources",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "instances",
		Short: "List EC2 instances in the configured region",
		Long:  "Lists EC2 instances using the read-only DescribeInstances API. Requires ec2:DescribeInstances.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil {
				return err
			}
			if cfg.Region == "" {
				return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")
			}

			instances, err := listEC2Instances(cmd.Context(), ec2.NewFromConfig(cfg))
			if err != nil {
				return apperr.Wrap("list EC2 instances", err)
			}
			return renderEC2Instances(cmd, settings.Output, instances)
		},
	})
	addEC2ResourceCommands(cmd, settings)
	return cmd
}

func listEC2Instances(ctx context.Context, client ec2DescribeInstancesAPI) ([]ec2InstanceInfo, error) {
	input := &ec2.DescribeInstancesInput{MaxResults: aws.Int32(1000)}
	var instances []ec2InstanceInfo

	for {
		page, err := client.DescribeInstances(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("describe instances: %w", err)
		}
		for _, reservation := range page.Reservations {
			for _, instance := range reservation.Instances {
				instances = append(instances, mapEC2Instance(instance))
			}
		}
		if page.NextToken == nil || *page.NextToken == "" {
			break
		}
		input.NextToken = page.NextToken
	}

	if instances == nil {
		instances = []ec2InstanceInfo{}
	}
	return instances, nil
}

func mapEC2Instance(instance types.Instance) ec2InstanceInfo {
	info := ec2InstanceInfo{
		InstanceID:   aws.ToString(instance.InstanceId),
		Name:         ec2InstanceName(instance.Tags),
		InstanceType: string(instance.InstanceType),
		PrivateIP:    aws.ToString(instance.PrivateIpAddress),
		PublicIP:     aws.ToString(instance.PublicIpAddress),
		LaunchTime:   instance.LaunchTime,
	}
	if instance.State != nil {
		info.State = string(instance.State.Name)
	}
	if instance.Placement != nil {
		info.AvailabilityZone = aws.ToString(instance.Placement.AvailabilityZone)
	}
	return info
}

func ec2InstanceName(tags []types.Tag) string {
	for _, tag := range tags {
		if aws.ToString(tag.Key) == "Name" {
			return aws.ToString(tag.Value)
		}
	}
	return ""
}

func renderEC2Instances(cmd *cobra.Command, format string, instances []ec2InstanceInfo) error {
	if format == "json" {
		return output.JSON(cmd.OutOrStdout(), instances)
	}
	rows := make([][]string, 0, len(instances))
	for _, instance := range instances {
		launchTime := ""
		if instance.LaunchTime != nil {
			launchTime = instance.LaunchTime.Format(time.RFC3339)
		}
		rows = append(rows, []string{
			instance.InstanceID,
			instance.Name,
			instance.State,
			instance.InstanceType,
			instance.AvailabilityZone,
			instance.PrivateIP,
			instance.PublicIP,
			launchTime,
		})
	}
	return output.Table(cmd.OutOrStdout(),
		[]string{"INSTANCE ID", "NAME", "STATE", "TYPE", "AZ", "PRIVATE IP", "PUBLIC IP", "LAUNCH TIME"},
		rows,
	)
}
