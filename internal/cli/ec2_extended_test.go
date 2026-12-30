package cli

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type fakeSnapshotsClient struct { pages []*ec2.DescribeSnapshotsOutput; err error; calls int }
func (f *fakeSnapshotsClient) DescribeSnapshots(_ context.Context,_ *ec2.DescribeSnapshotsInput,_ ...func(*ec2.Options))(*ec2.DescribeSnapshotsOutput,error){f.calls++;if f.err!=nil{return nil,f.err};return f.pages[f.calls-1],nil}

type fakeNetworkInterfacesClient struct { pages []*ec2.DescribeNetworkInterfacesOutput; err error; calls int }
func (f *fakeNetworkInterfacesClient) DescribeNetworkInterfaces(_ context.Context,_ *ec2.DescribeNetworkInterfacesInput,_ ...func(*ec2.Options))(*ec2.DescribeNetworkInterfacesOutput,error){f.calls++;if f.err!=nil{return nil,f.err};return f.pages[f.calls-1],nil}

func TestListEC2Snapshots(t *testing.T) {
	started:=time.Date(2026,time.December,1,0,0,0,0,time.UTC)
	client:=&fakeSnapshotsClient{pages:[]*ec2.DescribeSnapshotsOutput{
		{Snapshots:[]types.Snapshot{{SnapshotId:aws.String("snap-1"),VolumeId:aws.String("vol-1"),State:types.SnapshotStateCompleted,VolumeSize:aws.Int32(80),StartTime:&started,Encrypted:aws.Bool(true),OwnerId:aws.String("123")}},NextToken:aws.String("next")},
		{Snapshots:[]types.Snapshot{{SnapshotId:aws.String("snap-2"),State:types.SnapshotStatePending}}},
	}}
	got,err:=listEC2Snapshots(context.Background(),client);if err!=nil{t.Fatal(err)}
	if len(got)!=2||got[0].SnapshotID!="snap-1"||got[0].SizeGiB!=80||!got[0].Encrypted||got[1].SnapshotID!="snap-2"{t.Fatalf("unexpected snapshots: %+v",got)}
	if client.calls!=2{t.Fatalf("calls=%d, want 2",client.calls)}
}
func TestListEC2SnapshotsError(t *testing.T){want:=errors.New("denied");_,err:=listEC2Snapshots(context.Background(),&fakeSnapshotsClient{err:want});if !errors.Is(err,want){t.Fatalf("error=%v",err)}}

func TestListEC2NetworkInterfaces(t *testing.T) {
	client:=&fakeNetworkInterfacesClient{pages:[]*ec2.DescribeNetworkInterfacesOutput{
		{NetworkInterfaces:[]types.NetworkInterface{{NetworkInterfaceId:aws.String("eni-1"),Status:types.NetworkInterfaceStatusInUse,InterfaceType:types.NetworkInterfaceTypeInterface,PrivateIpAddress:aws.String("10.0.0.1"),VpcId:aws.String("vpc-1"),SubnetId:aws.String("subnet-1"),AvailabilityZone:aws.String("ap-south-1a"),Association:&types.NetworkInterfaceAssociation{PublicIp:aws.String("203.0.113.1")},Attachment:&types.NetworkInterfaceAttachment{InstanceId:aws.String("i-1"),DeviceIndex:aws.Int32(1)},Groups:[]types.GroupIdentifier{{GroupId:aws.String("sg-1")}}}},NextToken:aws.String("next")},
		{NetworkInterfaces:[]types.NetworkInterface{{NetworkInterfaceId:aws.String("eni-2")}}},
	}}
	got,err:=listEC2NetworkInterfaces(context.Background(),client);if err!=nil{t.Fatal(err)}
	if len(got)!=2||got[0].InterfaceID!="eni-1"||got[0].InstanceID!="i-1"||got[0].PublicIP!="203.0.113.1"||len(got[0].SecurityGroups)!=1{t.Fatalf("unexpected ENIs: %+v",got)}
	if client.calls!=2{t.Fatalf("calls=%d, want 2",client.calls)}
}
func TestListEC2NetworkInterfacesError(t *testing.T){want:=errors.New("denied");_,err:=listEC2NetworkInterfaces(context.Background(),&fakeNetworkInterfacesClient{err:want});if !errors.Is(err,want){t.Fatalf("error=%v",err)}}
