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

type fakeEC2Client struct {
	pages []*ec2.DescribeInstancesOutput
	err   error
	calls int
	tokens []string
}

func (f *fakeEC2Client) DescribeInstances(_ context.Context, input *ec2.DescribeInstancesInput, _ ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error) {
	f.calls++
	f.tokens = append(f.tokens, aws.ToString(input.NextToken))
	if f.err != nil {
		return nil, f.err
	}
	page := f.pages[f.calls-1]
	return page, nil
}

func TestListEC2InstancesPaginatesAndMapsFields(t *testing.T) {
	launchTime := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	client := &fakeEC2Client{pages: []*ec2.DescribeInstancesOutput{
		{
			Reservations: []types.Reservation{{Instances: []types.Instance{{
				InstanceId: aws.String("i-123"),
				InstanceType: types.InstanceTypeT3Micro,
				State: &types.InstanceState{Name: types.InstanceStateNameRunning},
				Placement: &types.Placement{AvailabilityZone: aws.String("ap-south-1a")},
				PrivateIpAddress: aws.String("10.0.0.10"),
				PublicIpAddress: aws.String("203.0.113.10"),
				LaunchTime: &launchTime,
				VpcId: aws.String("vpc-123"),
				SubnetId: aws.String("subnet-123"),
				KeyName: aws.String("prod-key"),
				PlatformDetails: aws.String("Linux/UNIX"),
				Architecture: types.ArchitectureValues(types.ArchitectureTypeX8664),
				RootDeviceName: aws.String("/dev/xvda"),
				IamInstanceProfile: &types.IamInstanceProfile{Arn: aws.String("arn:aws:iam::123456789012:instance-profile/app")},
				SecurityGroups: []types.GroupIdentifier{{GroupId: aws.String("sg-123"), GroupName: aws.String("web")}},
				Tags: []types.Tag{{Key: aws.String("Name"), Value: aws.String("web-01")}},
			}}}},
			NextToken: aws.String("page-2"),
		},
		{
			Reservations: []types.Reservation{{Instances: []types.Instance{{
				InstanceId: aws.String("i-456"),
				State: &types.InstanceState{Name: types.InstanceStateNameStopped},
			}}}},
		},
	}}

	got, err := listEC2Instances(context.Background(), client)
	if err != nil {
		t.Fatalf("listEC2Instances() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d instances, want 2", len(got))
	}
	if got[0].Name != "web-01" || got[0].State != "running" || got[0].AvailabilityZone != "ap-south-1a" {
		t.Fatalf("unexpected first instance: %+v", got[0])
	}
	if got[0].PrivateIP != "10.0.0.10" || got[0].PublicIP != "203.0.113.10" || got[0].LaunchTime == nil {
		t.Fatalf("missing instance details: %+v", got[0])
	}
	if got[0].VPCID != "vpc-123" || got[0].SubnetID != "subnet-123" || got[0].KeyName != "prod-key" {
		t.Fatalf("missing network or key details: %+v", got[0])
	}
	if got[0].PlatformDetails != "Linux/UNIX" || got[0].Architecture != string(types.ArchitectureTypeX8664) || got[0].RootDeviceName != "/dev/xvda" {
		t.Fatalf("missing platform details: %+v", got[0])
	}
	if got[0].IAMInstanceProfile != "arn:aws:iam::123456789012:instance-profile/app" || len(got[0].SecurityGroups) != 1 {
		t.Fatalf("missing IAM or security group details: %+v", got[0])
	}
	if got[1].InstanceID != "i-456" || got[1].State != "stopped" {
		t.Fatalf("unexpected second instance: %+v", got[1])
	}
	if client.calls != 2 || len(client.tokens) != 2 || client.tokens[1] != "page-2" {
		t.Fatalf("pagination not followed: calls=%d tokens=%v", client.calls, client.tokens)
	}
}

func TestListEC2InstancesReturnsAPIError(t *testing.T) {
	wantErr := errors.New("access denied")
	client := &fakeEC2Client{err: wantErr}
	if _, err := listEC2Instances(context.Background(), client); !errors.Is(err, wantErr) {
		t.Fatalf("listEC2Instances() error = %v, want wrapped access denied", err)
	}
}

