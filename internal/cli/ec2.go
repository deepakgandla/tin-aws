package cli

import (
	"context"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"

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

type ec2ControlAPI interface {
	ec2DescribeInstancesAPI
	StartInstances(context.Context, *ec2.StartInstancesInput, ...func(*ec2.Options)) (*ec2.StartInstancesOutput, error)
	StopInstances(context.Context, *ec2.StopInstancesInput, ...func(*ec2.Options)) (*ec2.StopInstancesOutput, error)
	RebootInstances(context.Context, *ec2.RebootInstancesInput, ...func(*ec2.Options)) (*ec2.RebootInstancesOutput, error)
	TerminateInstances(context.Context, *ec2.TerminateInstancesInput, ...func(*ec2.Options)) (*ec2.TerminateInstancesOutput, error)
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
	VPCID             string     `json:"vpc_id,omitempty"`
	SubnetID          string     `json:"subnet_id,omitempty"`
	KeyName           string     `json:"key_name,omitempty"`
	PlatformDetails   string     `json:"platform_details,omitempty"`
	Architecture      string     `json:"architecture,omitempty"`
	RootDeviceName    string     `json:"root_device_name,omitempty"`
	IAMInstanceProfile string    `json:"iam_instance_profile,omitempty"`
	SecurityGroups    []string   `json:"security_groups,omitempty"`
}

func newEC2Command(settings *config.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "ec2", Short: "Inspect and operate Amazon EC2 resources"}
	cmd.AddCommand(newEC2InspectCommand(settings))
	cmd.AddCommand(newEC2TopologyCommand(settings))
	cmd.AddCommand(newEC2HealthCommand(settings))
	cmd.AddCommand(newEC2ConsoleOutputCommand(settings))
	cmd.AddCommand(&cobra.Command{
		Use: "instances",
		Short: "Browse and manage EC2 instances in the configured region",
		Long: "Lists EC2 instances. In an interactive terminal, selected instances can be started, stopped, rebooted or terminated after confirmation.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil { return err }
			if cfg.Region == "" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
			client := ec2.NewFromConfig(cfg)
			instances, err := listEC2Instances(cmd.Context(), client)
			if err != nil { return apperr.Wrap("list EC2 instances", err) }
			if settings.Output == "json" { return renderEC2Instances(cmd, settings.Output, instances) }
			if isInteractiveTerminal() {
				program := tea.NewProgram(newEC2BrowserModel(cmd.Context(), instances, client), tea.WithAltScreen(), tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.OutOrStdout()))
				_, err := program.Run()
				return err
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
		if err != nil { return nil, fmt.Errorf("describe instances: %w", err) }
		for _, reservation := range page.Reservations {
			for _, instance := range reservation.Instances { instances = append(instances, mapEC2Instance(instance)) }
		}
		if page.NextToken == nil || *page.NextToken == "" { break }
		input.NextToken = page.NextToken
	}
	if instances == nil { instances = []ec2InstanceInfo{} }
	return instances, nil
}

func mapEC2Instance(instance types.Instance) ec2InstanceInfo {
	info := ec2InstanceInfo{
		InstanceID: aws.ToString(instance.InstanceId), Name: ec2InstanceName(instance.Tags),
		InstanceType: string(instance.InstanceType), PrivateIP: aws.ToString(instance.PrivateIpAddress),
		PublicIP: aws.ToString(instance.PublicIpAddress), LaunchTime: instance.LaunchTime,
		VPCID: aws.ToString(instance.VpcId), SubnetID: aws.ToString(instance.SubnetId),
		KeyName: aws.ToString(instance.KeyName), PlatformDetails: aws.ToString(instance.PlatformDetails),
		Architecture: string(instance.Architecture), RootDeviceName: aws.ToString(instance.RootDeviceName),
	}
	if instance.IamInstanceProfile != nil { info.IAMInstanceProfile = aws.ToString(instance.IamInstanceProfile.Arn) }
	for _, group := range instance.SecurityGroups {
		info.SecurityGroups = append(info.SecurityGroups, aws.ToString(group.GroupId)+" ("+aws.ToString(group.GroupName)+")")
	}
	if instance.State != nil { info.State = string(instance.State.Name) }
	if instance.Placement != nil { info.AvailabilityZone = aws.ToString(instance.Placement.AvailabilityZone) }
	return info
}

func ec2InstanceName(tags []types.Tag) string {
	for _, tag := range tags { if aws.ToString(tag.Key) == "Name" { return aws.ToString(tag.Value) } }
	return ""
}

func renderEC2Instances(cmd *cobra.Command, format string, instances []ec2InstanceInfo) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), instances) }
	rows := make([][]string, 0, len(instances))
	for _, instance := range instances {
		launchTime := ""
		if instance.LaunchTime != nil { launchTime = instance.LaunchTime.Format(time.RFC3339) }
		rows = append(rows, []string{instance.InstanceID, instance.Name, instance.State, instance.InstanceType, instance.AvailabilityZone, instance.PrivateIP, instance.PublicIP, launchTime})
	}
	return output.Table(cmd.OutOrStdout(), []string{"INSTANCE ID", "NAME", "STATE", "TYPE", "AZ", "PRIVATE IP", "PUBLIC IP", "LAUNCH TIME"}, rows)
}
