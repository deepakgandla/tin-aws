package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type fakeEC2InspectClient struct{out *ec2.DescribeInstancesOutput;err error;input *ec2.DescribeInstancesInput}
func(f *fakeEC2InspectClient)DescribeInstances(_ context.Context,in *ec2.DescribeInstancesInput,_ ...func(*ec2.Options))(*ec2.DescribeInstancesOutput,error){f.input=in;return f.out,f.err}

func TestInspectEC2InstanceMapsAttachedResources(t *testing.T){
	client:=&fakeEC2InspectClient{out:&ec2.DescribeInstancesOutput{Reservations:[]types.Reservation{{Instances:[]types.Instance{{
		InstanceId:aws.String("i-123"),State:&types.InstanceState{Name:types.InstanceStateNameRunning},
		BlockDeviceMappings:[]types.InstanceBlockDeviceMapping{{DeviceName:aws.String("/dev/xvda"),Ebs:&types.EbsInstanceBlockDevice{VolumeId:aws.String("vol-1"),Status:types.AttachmentStatusAttached,DeleteOnTermination:aws.Bool(true)}}},
		NetworkInterfaces:[]types.InstanceNetworkInterface{{NetworkInterfaceId:aws.String("eni-1"),PrivateIpAddress:aws.String("10.0.0.5"),SubnetId:aws.String("subnet-1"),VpcId:aws.String("vpc-1"),Attachment:&types.InstanceNetworkInterfaceAttachment{DeviceIndex:aws.Int32(0)},Groups:[]types.GroupIdentifier{{GroupId:aws.String("sg-1")}}}},
	}}}}}}
	got,err:=inspectEC2Instance(context.Background(),client,"i-123");if err!=nil{t.Fatal(err)}
	if aws.ToString(client.input.InstanceIds[0])!="i-123"{t.Fatalf("instance ID not passed: %+v",client.input)}
	if got.Instance.InstanceID!="i-123"||len(got.Volumes)!=1||got.Volumes[0].VolumeID!="vol-1"||!got.Volumes[0].DeleteOnTermination{t.Fatalf("unexpected volumes: %+v",got)}
	if len(got.NetworkInterfaces)!=1||got.NetworkInterfaces[0].InterfaceID!="eni-1"||got.NetworkInterfaces[0].DeviceIndex!=0||got.NetworkInterfaces[0].VPCID!="vpc-1"||len(got.NetworkInterfaces[0].SecurityGroups)!=1{t.Fatalf("unexpected ENIs: %+v",got.NetworkInterfaces)}
}
func TestInspectEC2InstanceHandlesUnattachedENI(t *testing.T){
	client:=&fakeEC2InspectClient{out:&ec2.DescribeInstancesOutput{Reservations:[]types.Reservation{{Instances:[]types.Instance{{NetworkInterfaces:[]types.InstanceNetworkInterface{{NetworkInterfaceId:aws.String("eni-2")}}}}}}}}
	got,err:=inspectEC2Instance(context.Background(),client,"i-1");if err!=nil{t.Fatal(err)}
	if len(got.NetworkInterfaces)!=1||got.NetworkInterfaces[0].InterfaceID!="eni-2"{t.Fatalf("unexpected inspection: %+v",got)}
}
func TestInspectEC2InstanceErrors(t *testing.T){
	want:=errors.New("denied");_,err:=inspectEC2Instance(context.Background(),&fakeEC2InspectClient{err:want},"i-1");if !errors.Is(err,want){t.Fatalf("error=%v",err)}
	_,err=inspectEC2Instance(context.Background(),&fakeEC2InspectClient{out:&ec2.DescribeInstancesOutput{}},"i-1");if err==nil{t.Fatal("expected missing instance error")}
}
