package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type fakeSecurityGroupsClient struct {
	pages []*ec2.DescribeSecurityGroupsOutput
	err error
	calls int
}

func (f *fakeSecurityGroupsClient) DescribeSecurityGroups(_ context.Context, _ *ec2.DescribeSecurityGroupsInput, _ ...func(*ec2.Options)) (*ec2.DescribeSecurityGroupsOutput, error) {
	f.calls++
	if f.err != nil { return nil, f.err }
	return f.pages[f.calls-1], nil
}

type fakeVolumesClient struct {
	pages []*ec2.DescribeVolumesOutput
	err error
	calls int
}

func (f *fakeVolumesClient) DescribeVolumes(_ context.Context, _ *ec2.DescribeVolumesInput, _ ...func(*ec2.Options)) (*ec2.DescribeVolumesOutput, error) {
	f.calls++
	if f.err != nil { return nil, f.err }
	return f.pages[f.calls-1], nil
}

func TestListEC2SecurityGroupsMapsRulesAndPaginates(t *testing.T) {
	client := &fakeSecurityGroupsClient{pages: []*ec2.DescribeSecurityGroupsOutput{
		{SecurityGroups: []types.SecurityGroup{{
			GroupId: aws.String("sg-123"), GroupName: aws.String("web"), VpcId: aws.String("vpc-123"),
			IpPermissions: []types.IpPermission{{
				IpProtocol: aws.String("tcp"), FromPort: aws.Int32(443), ToPort: aws.Int32(443),
				IpRanges: []types.IpRange{{CidrIp: aws.String("10.0.0.0/8")}},
				Ipv6Ranges: []types.Ipv6Range{{CidrIpv6: aws.String("2001:db8::/32")}},
			}},
		}}, NextToken: aws.String("next")},
		{SecurityGroups: []types.SecurityGroup{{GroupId: aws.String("sg-456")}}},
	}}
	got, err := listEC2SecurityGroups(context.Background(), client)
	if err != nil { t.Fatalf("listEC2SecurityGroups() error = %v", err) }
	if len(got) != 2 || got[0].GroupID != "sg-123" { t.Fatalf("unexpected groups: %+v", got) }
	if len(got[0].InboundRules) != 1 || len(got[0].InboundRules[0].Sources) != 2 {
		t.Fatalf("unexpected ingress rules: %+v", got[0].InboundRules)
	}
	if client.calls != 2 { t.Fatalf("calls = %d, want 2", client.calls) }
}

func TestListEC2SecurityGroupsReturnsAPIError(t *testing.T) {
	wantErr := errors.New("access denied")
	_, err := listEC2SecurityGroups(context.Background(), &fakeSecurityGroupsClient{err: wantErr})
	if !errors.Is(err, wantErr) { t.Fatalf("error = %v, want wrapped access denied", err) }
}

func TestListEC2VolumesMapsAttachmentsAndPaginates(t *testing.T) {
	client := &fakeVolumesClient{pages: []*ec2.DescribeVolumesOutput{
		{Volumes: []types.Volume{{
			VolumeId: aws.String("vol-123"), Size: aws.Int32(100), VolumeType: types.VolumeTypeGp3,
			State: types.VolumeStateInUse, AvailabilityZone: aws.String("ap-south-1a"), Encrypted: aws.Bool(true),
			Attachments: []types.VolumeAttachment{{InstanceId: aws.String("i-123"), Device: aws.String("/dev/xvda"), State: types.VolumeAttachmentStateAttached}},
		}}, NextToken: aws.String("next")},
		{Volumes: []types.Volume{{VolumeId: aws.String("vol-456"), State: types.VolumeStateAvailable}}},
	}}
	got, err := listEC2Volumes(context.Background(), client)
	if err != nil { t.Fatalf("listEC2Volumes() error = %v", err) }
	if len(got) != 2 || got[0].VolumeID != "vol-123" || got[0].SizeGiB != 100 || !got[0].Encrypted {
		t.Fatalf("unexpected volumes: %+v", got)
	}
	if len(got[0].Attachments) != 1 || got[0].Attachments[0].InstanceID != "i-123" {
		t.Fatalf("unexpected attachments: %+v", got[0].Attachments)
	}
	if client.calls != 2 { t.Fatalf("calls = %d, want 2", client.calls) }
}

func TestListEC2VolumesReturnsAPIError(t *testing.T) {
	wantErr := errors.New("access denied")
	_, err := listEC2Volumes(context.Background(), &fakeVolumesClient{err: wantErr})
	if !errors.Is(err, wantErr) { t.Fatalf("error = %v, want wrapped access denied", err) }
}
