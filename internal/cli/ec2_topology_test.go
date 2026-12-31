package cli

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type fakeTopology struct{}
func(fakeTopology)DescribeInstances(_ context.Context,_ *ec2.DescribeInstancesInput,_ ...func(*ec2.Options))(*ec2.DescribeInstancesOutput,error){return &ec2.DescribeInstancesOutput{Reservations:[]types.Reservation{{Instances:[]types.Instance{{InstanceId:aws.String("i-1"),NetworkInterfaces:[]types.InstanceNetworkInterface{{NetworkInterfaceId:aws.String("eni-1"),SubnetId:aws.String("subnet-1"),VpcId:aws.String("vpc-1"),PrivateIpAddress:aws.String("10.0.1.5"),Groups:[]types.GroupIdentifier{{GroupId:aws.String("sg-1")}}}},BlockDeviceMappings:[]types.InstanceBlockDeviceMapping{{DeviceName:aws.String("/dev/xvda"),Ebs:&types.EbsInstanceBlockDevice{VolumeId:aws.String("vol-1")}}}}}}},nil}
func(fakeTopology)DescribeSubnets(_ context.Context,_ *ec2.DescribeSubnetsInput,_ ...func(*ec2.Options))(*ec2.DescribeSubnetsOutput,error){return &ec2.DescribeSubnetsOutput{Subnets:[]types.Subnet{{SubnetId:aws.String("subnet-1"),VpcId:aws.String("vpc-1"),CidrBlock:aws.String("10.0.1.0/24")}}},nil}
func(fakeTopology)DescribeRouteTables(_ context.Context,in *ec2.DescribeRouteTablesInput,_ ...func(*ec2.Options))(*ec2.DescribeRouteTablesOutput,error){if len(in.Filters)>0&&aws.ToString(in.Filters[0].Name)=="association.subnet-id"{return &ec2.DescribeRouteTablesOutput{RouteTables:[]types.RouteTable{{RouteTableId:aws.String("rtb-1"),Associations:[]types.RouteTableAssociation{{SubnetId:aws.String("subnet-1")}},Routes:[]types.Route{{DestinationCidrBlock:aws.String("0.0.0.0/0"),GatewayId:aws.String("igw-1"),State:types.RouteStateActive}}}}},nil};return &ec2.DescribeRouteTablesOutput{},nil}
func(fakeTopology)DescribeNetworkAcls(_ context.Context,_ *ec2.DescribeNetworkAclsInput,_ ...func(*ec2.Options))(*ec2.DescribeNetworkAclsOutput,error){return &ec2.DescribeNetworkAclsOutput{NetworkAcls:[]types.NetworkAcl{{NetworkAclId:aws.String("acl-1"),Associations:[]types.NetworkAclAssociation{{SubnetId:aws.String("subnet-1")}}}}},nil}
func(fakeTopology)DescribeSecurityGroups(_ context.Context,_ *ec2.DescribeSecurityGroupsInput,_ ...func(*ec2.Options))(*ec2.DescribeSecurityGroupsOutput,error){return &ec2.DescribeSecurityGroupsOutput{SecurityGroups:[]types.SecurityGroup{{GroupId:aws.String("sg-1"),GroupName:aws.String("web"),IpPermissions:[]types.IpPermission{{IpProtocol:aws.String("tcp"),IpRanges:[]types.IpRange{{CidrIp:aws.String("0.0.0.0/0")}}}}}}},nil}
func(fakeTopology)DescribeVolumes(_ context.Context,_ *ec2.DescribeVolumesInput,_ ...func(*ec2.Options))(*ec2.DescribeVolumesOutput,error){return &ec2.DescribeVolumesOutput{Volumes:[]types.Volume{{VolumeId:aws.String("vol-1"),Size:aws.Int32(20),VolumeType:types.VolumeTypeGp3,Encrypted:aws.Bool(true),State:types.VolumeStateInUse}}},nil}
func TestBuildEC2TopologyMapsNetworkAndFindings(t *testing.T){got,err:=buildEC2Topology(context.Background(),fakeTopology{},"i-1");if err!=nil{t.Fatal(err)};if got.Instance.InstanceID!="i-1"||len(got.Network)!=1||got.Network[0].RouteTableID!="rtb-1"||got.Network[0].NetworkACLID!="acl-1"||len(got.Volumes)!=1{t.Fatalf("unexpected topology: %+v",got)};if len(got.Findings)==0{t.Fatal("expected public ingress finding")}}
