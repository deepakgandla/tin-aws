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

type ec2InspectAPI interface {
	DescribeInstances(context.Context, *ec2.DescribeInstancesInput, ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error)
}

type ec2InstanceInspection struct {
	Instance ec2InstanceInfo `json:"instance"`
	Volumes []ec2InstanceVolume `json:"volumes"`
	NetworkInterfaces []ec2InstanceNetworkInterface `json:"network_interfaces"`
}

type ec2InstanceVolume struct {
	VolumeID string `json:"volume_id"`
	Device string `json:"device"`
	Status string `json:"status,omitempty"`
	DeleteOnTermination bool `json:"delete_on_termination"`
}

type ec2InstanceNetworkInterface struct {
	InterfaceID string `json:"interface_id"`
	DeviceIndex int32 `json:"device_index"`
	PrivateIP string `json:"private_ip,omitempty"`
	PublicIP string `json:"public_ip,omitempty"`
	SubnetID string `json:"subnet_id,omitempty"`
	VPCID string `json:"vpc_id,omitempty"`
	SecurityGroups []string `json:"security_groups,omitempty"`
}

func newEC2InspectCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{Use:"inspect INSTANCE_ID", Short:"Inspect an EC2 instance and its attached resources", Long:"Shows an EC2 instance together with its attached EBS volumes, network interfaces and security groups. Requires ec2:DescribeInstances.", Args:cobra.ExactArgs(1), RunE:func(cmd *cobra.Command,args []string) error {
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err}
		if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		inspection,err:=inspectEC2Instance(cmd.Context(),ec2.NewFromConfig(cfg),args[0]);if err!=nil{return apperr.Wrap("inspect EC2 instance",err)}
		return renderEC2InstanceInspection(cmd,settings.Output,inspection)
	}}
}

func inspectEC2Instance(ctx context.Context,client ec2InspectAPI,instanceID string)(ec2InstanceInspection,error){
	result,err:=client.DescribeInstances(ctx,&ec2.DescribeInstancesInput{InstanceIds:[]string{instanceID}})
	if err!=nil{return ec2InstanceInspection{},fmt.Errorf("describe instance: %w",err)}
	if len(result.Reservations)==0||len(result.Reservations[0].Instances)==0{return ec2InstanceInspection{},fmt.Errorf("instance %q was not returned by EC2",instanceID)}
	instance:=result.Reservations[0].Instances[0]
	out:=ec2InstanceInspection{Instance:mapEC2Instance(instance),Volumes:[]ec2InstanceVolume{},NetworkInterfaces:[]ec2InstanceNetworkInterface{}}
	for _,mapping:=range instance.BlockDeviceMappings{
		if mapping.Ebs==nil{continue}
		volume:=ec2InstanceVolume{VolumeID:aws.ToString(mapping.Ebs.VolumeId),Device:aws.ToString(mapping.DeviceName),DeleteOnTermination:aws.ToBool(mapping.Ebs.DeleteOnTermination)}
		if mapping.Ebs.Status!=""{volume.Status=string(mapping.Ebs.Status)}
		out.Volumes=append(out.Volumes,volume)
	}
	for _,eni:=range instance.NetworkInterfaces{
		item:=ec2InstanceNetworkInterface{InterfaceID:aws.ToString(eni.NetworkInterfaceId),PrivateIP:aws.ToString(eni.PrivateIpAddress),SubnetID:aws.ToString(eni.SubnetId),VPCID:aws.ToString(eni.VpcId)}
		if eni.Attachment!=nil{item.DeviceIndex=aws.ToInt32(eni.Attachment.DeviceIndex)}
		if eni.Association!=nil{item.PublicIP=aws.ToString(eni.Association.PublicIp)}
		for _,group:=range eni.Groups{item.SecurityGroups=append(item.SecurityGroups,aws.ToString(group.GroupId))}
		out.NetworkInterfaces=append(out.NetworkInterfaces,item)
	}
	return out,nil
}

func renderEC2InstanceInspection(cmd *cobra.Command,format string,v ec2InstanceInspection)error{
	if format=="json"{return output.JSON(cmd.OutOrStdout(),v)}
	i:=v.Instance
	rows:=[][]string{
		{"Instance ID",i.InstanceID},{"Name",i.Name},{"State",i.State},{"Type",i.InstanceType},{"AZ",i.AvailabilityZone},
		{"VPC",i.VPCID},{"Subnet",i.SubnetID},{"Private IP",i.PrivateIP},{"Public IP",i.PublicIP},{"Key pair",i.KeyName},
		{"Platform",i.PlatformDetails},{"Architecture",i.Architecture},{"IAM profile",i.IAMInstanceProfile},
	}
	if i.LaunchTime!=nil{rows=append(rows,[]string{"Launch time",i.LaunchTime.Format(time.RFC3339)})}
	if err:=output.Table(cmd.OutOrStdout(),[]string{"INSTANCE","VALUE"},rows);err!=nil{return err}
	if _,err:=fmt.Fprintln(cmd.OutOrStdout(),"\nAttached EBS volumes");err!=nil{return err}
	volumeRows:=make([][]string,0,len(v.Volumes));for _,item:=range v.Volumes{volumeRows=append(volumeRows,[]string{item.VolumeID,item.Device,item.Status,fmt.Sprint(item.DeleteOnTermination)})}
	if err:=output.Table(cmd.OutOrStdout(),[]string{"VOLUME ID","DEVICE","STATUS","DELETE ON TERMINATION"},volumeRows);err!=nil{return err}
	if _,err:=fmt.Fprintln(cmd.OutOrStdout(),"\nNetwork interfaces");err!=nil{return err}
	eniRows:=make([][]string,0,len(v.NetworkInterfaces));for _,item:=range v.NetworkInterfaces{eniRows=append(eniRows,[]string{item.InterfaceID,fmt.Sprint(item.DeviceIndex),item.PrivateIP,item.PublicIP,item.SubnetID,item.VPCID,fmt.Sprint(item.SecurityGroups)})}
	return output.Table(cmd.OutOrStdout(),[]string{"ENI ID","DEVICE INDEX","PRIVATE IP","PUBLIC IP","SUBNET","VPC","SECURITY GROUPS"},eniRows)
}
