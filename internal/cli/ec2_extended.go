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

type ec2DescribeSnapshotsAPI interface {
	DescribeSnapshots(context.Context, *ec2.DescribeSnapshotsInput, ...func(*ec2.Options)) (*ec2.DescribeSnapshotsOutput, error)
}

type ec2DescribeNetworkInterfacesAPI interface {
	DescribeNetworkInterfaces(context.Context, *ec2.DescribeNetworkInterfacesInput, ...func(*ec2.Options)) (*ec2.DescribeNetworkInterfacesOutput, error)
}

type ec2SnapshotInfo struct {
	SnapshotID string     `json:"snapshot_id"`
	VolumeID   string     `json:"volume_id"`
	State      string     `json:"state"`
	SizeGiB    int32      `json:"size_gib"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	Encrypted  bool       `json:"encrypted"`
	OwnerID    string     `json:"owner_id,omitempty"`
	Description string    `json:"description,omitempty"`
}

type ec2NetworkInterfaceInfo struct {
	InterfaceID    string   `json:"interface_id"`
	Description    string   `json:"description,omitempty"`
	Status         string   `json:"status"`
	VPCID          string   `json:"vpc_id,omitempty"`
	SubnetID       string   `json:"subnet_id,omitempty"`
	AvailabilityZone string `json:"availability_zone,omitempty"`
	PrivateIP      string   `json:"private_ip,omitempty"`
	PublicIP       string   `json:"public_ip,omitempty"`
	InterfaceType  string   `json:"interface_type,omitempty"`
	InstanceID     string   `json:"instance_id,omitempty"`
	DeviceIndex    int32    `json:"device_index,omitempty"`
	SecurityGroups []string `json:"security_groups,omitempty"`
}

func addEC2ExtendedCommands(cmd *cobra.Command, settings *config.Config) {
	cmd.AddCommand(newEC2SnapshotsCommand(settings))
	cmd.AddCommand(newEC2NetworkInterfacesCommand(settings))
}

func newEC2SnapshotsCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{Use:"snapshots", Short:"List EBS snapshots owned by this account", Args:cobra.NoArgs, RunE:func(cmd *cobra.Command,args []string) error {
		cfg,err:=loadAWSConfig(cmd.Context(),*settings); if err!=nil{return err}
		if cfg.Region=="" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
		items,err:=listEC2Snapshots(cmd.Context(),ec2.NewFromConfig(cfg)); if err!=nil{return apperr.Wrap("list EBS snapshots",err)}
		return renderEC2Snapshots(cmd,settings.Output,items)
	}}
}

func newEC2NetworkInterfacesCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{Use:"network-interfaces", Aliases:[]string{"enis"}, Short:"List EC2 network interfaces", Args:cobra.NoArgs, RunE:func(cmd *cobra.Command,args []string) error {
		cfg,err:=loadAWSConfig(cmd.Context(),*settings); if err!=nil{return err}
		if cfg.Region=="" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
		items,err:=listEC2NetworkInterfaces(cmd.Context(),ec2.NewFromConfig(cfg)); if err!=nil{return apperr.Wrap("list EC2 network interfaces",err)}
		return renderEC2NetworkInterfaces(cmd,settings.Output,items)
	}}
}

func listEC2Snapshots(ctx context.Context, client ec2DescribeSnapshotsAPI) ([]ec2SnapshotInfo,error) {
	input:=&ec2.DescribeSnapshotsInput{OwnerIds:[]string{"self"},MaxResults:aws.Int32(1000)}
	items:=make([]ec2SnapshotInfo,0)
	for { page,err:=client.DescribeSnapshots(ctx,input); if err!=nil{return nil,fmt.Errorf("describe snapshots: %w",err)}
		for _,v:=range page.Snapshots { items=append(items,ec2SnapshotInfo{SnapshotID:aws.ToString(v.SnapshotId),VolumeID:aws.ToString(v.VolumeId),State:string(v.State),SizeGiB:aws.ToInt32(v.VolumeSize),StartedAt:v.StartTime,Encrypted:aws.ToBool(v.Encrypted),OwnerID:aws.ToString(v.OwnerId),Description:aws.ToString(v.Description)}) }
		if page.NextToken==nil || aws.ToString(page.NextToken)=="" {break}; input.NextToken=page.NextToken
	}
	return items,nil
}

func listEC2NetworkInterfaces(ctx context.Context, client ec2DescribeNetworkInterfacesAPI) ([]ec2NetworkInterfaceInfo,error) {
	input:=&ec2.DescribeNetworkInterfacesInput{MaxResults:aws.Int32(1000)}
	items:=make([]ec2NetworkInterfaceInfo,0)
	for { page,err:=client.DescribeNetworkInterfaces(ctx,input); if err!=nil{return nil,fmt.Errorf("describe network interfaces: %w",err)}
		for _,v:=range page.NetworkInterfaces {
			info:=ec2NetworkInterfaceInfo{InterfaceID:aws.ToString(v.NetworkInterfaceId),Description:aws.ToString(v.Description),Status:string(v.Status),VPCID:aws.ToString(v.VpcId),SubnetID:aws.ToString(v.SubnetId),AvailabilityZone:aws.ToString(v.AvailabilityZone),PrivateIP:aws.ToString(v.PrivateIpAddress),InterfaceType:string(v.InterfaceType)}
			if v.Association!=nil {info.PublicIP=aws.ToString(v.Association.PublicIp)}
			if v.Attachment!=nil {info.InstanceID=aws.ToString(v.Attachment.InstanceId);info.DeviceIndex=aws.ToInt32(v.Attachment.DeviceIndex)}
			for _,g:=range v.Groups {info.SecurityGroups=append(info.SecurityGroups,aws.ToString(g.GroupId))}
			items=append(items,info)
		}
		if page.NextToken==nil || aws.ToString(page.NextToken)=="" {break}; input.NextToken=page.NextToken
	}
	return items,nil
}

func renderEC2Snapshots(cmd *cobra.Command,format string,items []ec2SnapshotInfo) error {
	if format=="json" {return output.JSON(cmd.OutOrStdout(),items)}
	rows:=make([][]string,0,len(items)); for _,v:=range items {started:="";if v.StartedAt!=nil{started=v.StartedAt.Format(time.RFC3339)};rows=append(rows,[]string{v.SnapshotID,v.VolumeID,v.State,fmt.Sprint(v.SizeGiB),fmt.Sprint(v.Encrypted),started,v.Description})}
	return output.Table(cmd.OutOrStdout(),[]string{"SNAPSHOT ID","VOLUME ID","STATE","SIZE GiB","ENCRYPTED","STARTED","DESCRIPTION"},rows)
}

func renderEC2NetworkInterfaces(cmd *cobra.Command,format string,items []ec2NetworkInterfaceInfo) error {
	if format=="json" {return output.JSON(cmd.OutOrStdout(),items)}
	rows:=make([][]string,0,len(items)); for _,v:=range items {rows=append(rows,[]string{v.InterfaceID,v.Status,v.InterfaceType,v.InstanceID,v.PrivateIP,v.PublicIP,v.SubnetID,v.AvailabilityZone})}
	return output.Table(cmd.OutOrStdout(),[]string{"ENI ID","STATUS","TYPE","INSTANCE","PRIVATE IP","PUBLIC IP","SUBNET","AZ"},rows)
}

var _ = types.SnapshotStateCompleted
