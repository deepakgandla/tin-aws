package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type ec2DescribeSecurityGroupsAPI interface {
	DescribeSecurityGroups(context.Context, *ec2.DescribeSecurityGroupsInput, ...func(*ec2.Options)) (*ec2.DescribeSecurityGroupsOutput, error)
}

type ec2DescribeVolumesAPI interface {
	DescribeVolumes(context.Context, *ec2.DescribeVolumesInput, ...func(*ec2.Options)) (*ec2.DescribeVolumesOutput, error)
}

type ec2SecurityGroupInfo struct {
	GroupID      string                  `json:"group_id"`
	GroupName    string                  `json:"group_name"`
	Description  string                  `json:"description"`
	VPCID        string                  `json:"vpc_id"`
	InboundRules []ec2SecurityGroupRule  `json:"inbound_rules"`
	OutboundRules []ec2SecurityGroupRule `json:"outbound_rules"`
}

type ec2SecurityGroupRule struct {
	Protocol string   `json:"protocol"`
	FromPort *int32   `json:"from_port,omitempty"`
	ToPort   *int32   `json:"to_port,omitempty"`
	Sources  []string `json:"sources"`
}

type ec2VolumeInfo struct {
	VolumeID   string                 `json:"volume_id"`
	SizeGiB    int32                  `json:"size_gib"`
	VolumeType string                 `json:"volume_type"`
	State      string                 `json:"state"`
	AZ         string                 `json:"availability_zone"`
	Encrypted  bool                   `json:"encrypted"`
	Attachments []ec2VolumeAttachment `json:"attachments"`
}

type ec2VolumeAttachment struct {
	InstanceID string `json:"instance_id"`
	Device     string `json:"device"`
	State      string `json:"state"`
}

func addEC2ResourceCommands(cmd *cobra.Command, settings *config.Config) {
	cmd.AddCommand(newEC2SecurityGroupsCommand(settings))
	cmd.AddCommand(newEC2VolumesCommand(settings))
	addEC2ExtendedCommands(cmd, settings)
}

func newEC2SecurityGroupsCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "security-groups",
		Short: "List EC2 security groups and their rules",
		Long:  "Lists security groups and ingress/egress rules using the read-only DescribeSecurityGroups API. Requires ec2:DescribeSecurityGroups.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil {
				return err
			}
			if cfg.Region == "" {
				return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")
			}
			groups, err := listEC2SecurityGroups(cmd.Context(), ec2.NewFromConfig(cfg))
			if err != nil {
				return apperr.Wrap("list EC2 security groups", err)
			}
			return renderEC2SecurityGroups(cmd, settings.Output, groups)
		},
	}
}

func newEC2VolumesCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{
		Use:   "volumes",
		Short: "List EBS volumes and attachment details",
		Long:  "Lists EBS volumes using the read-only DescribeVolumes API. Requires ec2:DescribeVolumes.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil {
				return err
			}
			if cfg.Region == "" {
				return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")
			}
			volumes, err := listEC2Volumes(cmd.Context(), ec2.NewFromConfig(cfg))
			if err != nil {
				return apperr.Wrap("list EBS volumes", err)
			}
			return renderEC2Volumes(cmd, settings.Output, volumes)
		},
	}
}

func listEC2SecurityGroups(ctx context.Context, client ec2DescribeSecurityGroupsAPI) ([]ec2SecurityGroupInfo, error) {
	input := &ec2.DescribeSecurityGroupsInput{MaxResults: aws.Int32(1000)}
	groups := make([]ec2SecurityGroupInfo, 0)
	for {
		page, err := client.DescribeSecurityGroups(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("describe security groups: %w", err)
		}
		for _, group := range page.SecurityGroups {
			groups = append(groups, mapEC2SecurityGroup(group))
		}
		if page.NextToken == nil || aws.ToString(page.NextToken) == "" {
			break
		}
		input.NextToken = page.NextToken
	}
	return groups, nil
}

func mapEC2SecurityGroup(group types.SecurityGroup) ec2SecurityGroupInfo {
	info := ec2SecurityGroupInfo{
		GroupID: aws.ToString(group.GroupId),
		GroupName: aws.ToString(group.GroupName),
		Description: aws.ToString(group.Description),
		VPCID: aws.ToString(group.VpcId),
		InboundRules: mapEC2SecurityGroupRules(group.IpPermissions),
		OutboundRules: mapEC2SecurityGroupRules(group.IpPermissionsEgress),
	}
	return info
}

func mapEC2SecurityGroupRules(permissions []types.IpPermission) []ec2SecurityGroupRule {
	rules := make([]ec2SecurityGroupRule, 0, len(permissions))
	for _, permission := range permissions {
		rule := ec2SecurityGroupRule{
			Protocol: aws.ToString(permission.IpProtocol),
			FromPort: permission.FromPort,
			ToPort: permission.ToPort,
			Sources: make([]string, 0),
		}
		for _, source := range permission.IpRanges {
			rule.Sources = append(rule.Sources, aws.ToString(source.CidrIp))
		}
		for _, source := range permission.Ipv6Ranges {
			rule.Sources = append(rule.Sources, aws.ToString(source.CidrIpv6))
		}
		for _, source := range permission.PrefixListIds {
			rule.Sources = append(rule.Sources, "prefix-list:"+aws.ToString(source.PrefixListId))
		}
		for _, source := range permission.UserIdGroupPairs {
			rule.Sources = append(rule.Sources, "security-group:"+aws.ToString(source.GroupId))
		}
		rules = append(rules, rule)
	}
	return rules
}

func listEC2Volumes(ctx context.Context, client ec2DescribeVolumesAPI) ([]ec2VolumeInfo, error) {
	input := &ec2.DescribeVolumesInput{MaxResults: aws.Int32(500)}
	volumes := make([]ec2VolumeInfo, 0)
	for {
		page, err := client.DescribeVolumes(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("describe volumes: %w", err)
		}
		for _, volume := range page.Volumes {
			volumes = append(volumes, mapEC2Volume(volume))
		}
		if page.NextToken == nil || aws.ToString(page.NextToken) == "" {
			break
		}
		input.NextToken = page.NextToken
	}
	return volumes, nil
}

func mapEC2Volume(volume types.Volume) ec2VolumeInfo {
	info := ec2VolumeInfo{
		VolumeID: aws.ToString(volume.VolumeId),
		SizeGiB: aws.ToInt32(volume.Size),
		VolumeType: string(volume.VolumeType),
		State: string(volume.State),
		AZ: aws.ToString(volume.AvailabilityZone),
		Encrypted: aws.ToBool(volume.Encrypted),
		Attachments: make([]ec2VolumeAttachment, 0, len(volume.Attachments)),
	}
	for _, attachment := range volume.Attachments {
		info.Attachments = append(info.Attachments, ec2VolumeAttachment{
			InstanceID: aws.ToString(attachment.InstanceId),
			Device: aws.ToString(attachment.Device),
			State: string(attachment.State),
		})
	}
	return info
}

func renderEC2SecurityGroups(cmd *cobra.Command, format string, groups []ec2SecurityGroupInfo) error {
	if format == "json" {
		return output.JSON(cmd.OutOrStdout(), groups)
	}
	rows := make([][]string, 0, len(groups))
	for _, group := range groups {
		rows = append(rows, []string{group.GroupID, group.GroupName, group.VPCID, fmt.Sprint(len(group.InboundRules)), fmt.Sprint(len(group.OutboundRules)), group.Description})
	}
	return output.Table(cmd.OutOrStdout(), []string{"GROUP ID", "NAME", "VPC ID", "INBOUND", "OUTBOUND", "DESCRIPTION"}, rows)
}

func renderEC2Volumes(cmd *cobra.Command, format string, volumes []ec2VolumeInfo) error {
	if format == "json" {
		return output.JSON(cmd.OutOrStdout(), volumes)
	}
	rows := make([][]string, 0, len(volumes))
	for _, volume := range volumes {
		attachments := make([]string, 0, len(volume.Attachments))
		for _, attachment := range volume.Attachments {
			attachments = append(attachments, attachment.InstanceID+":"+attachment.Device+" ("+attachment.State+")")
		}
		rows = append(rows, []string{volume.VolumeID, fmt.Sprint(volume.SizeGiB), volume.VolumeType, volume.State, volume.AZ, fmt.Sprint(volume.Encrypted), strings.Join(attachments, ",")})
	}
	return output.Table(cmd.OutOrStdout(), []string{"VOLUME ID", "SIZE GiB", "TYPE", "STATE", "AZ", "ENCRYPTED", "ATTACHMENTS"}, rows)
}
