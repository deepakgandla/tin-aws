package cli

import (
	"context"
	"errors"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
)

type fakeRDSClient struct {
	pages []*rds.DescribeDBInstancesOutput
	err error
	calls int
	markers []string
}

func (f *fakeRDSClient) DescribeDBInstances(_ context.Context, input *rds.DescribeDBInstancesInput, _ ...func(*rds.Options)) (*rds.DescribeDBInstancesOutput, error) {
	f.calls++
	f.markers = append(f.markers, aws.ToString(input.Marker))
	if f.err != nil {
		return nil, f.err
	}
	return f.pages[f.calls-1], nil
}

func TestListRDSInstancesPaginatesAndMapsFields(t *testing.T) {
	created := time.Date(2026, time.December, 1, 2, 3, 4, 0, time.UTC)
	client := &fakeRDSClient{pages: []*rds.DescribeDBInstancesOutput{
		{
			DBInstances: []types.DBInstance{{
				DBInstanceIdentifier: aws.String("orders-prod"),
				DBInstanceStatus: aws.String("available"),
				Engine: aws.String("postgres"),
				EngineVersion: aws.String("16.4"),
				DBInstanceClass: aws.String("db.r6g.large"),
				Endpoint: &types.Endpoint{Address: aws.String("orders.example.rds.amazonaws.com"), Port: aws.Int32(5432)},
				AllocatedStorage: aws.Int32(200),
				StorageType: aws.String("gp3"),
				MultiAZ: aws.Bool(true),
				StorageEncrypted: aws.Bool(true),
				PubliclyAccessible: aws.Bool(false),
				DBSubnetGroup: &types.DBSubnetGroup{VpcId: aws.String("vpc-123")},
				VpcSecurityGroups: []types.VpcSecurityGroupMembership{{VpcSecurityGroupId: aws.String("sg-123")}},
				DBParameterGroups: []types.DBParameterGroupStatus{{DBParameterGroupName: aws.String("default.postgres16")}},
				InstanceCreateTime: &created,
			}},
			Marker: aws.String("page-2"),
		},
		{DBInstances: []types.DBInstance{{DBInstanceIdentifier: aws.String("analytics")}}},
	}}

	got, err := listRDSInstances(context.Background(), client)
	if err != nil {
		t.Fatalf("listRDSInstances() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d instances, want 2", len(got))
	}
	first := got[0]
	if first.Identifier != "orders-prod" || first.Status != "available" || first.Engine != "postgres" || first.EngineVersion != "16.4" || first.InstanceClass != "db.r6g.large" {
		t.Fatalf("unexpected instance identity: %+v", first)
	}
	if first.Endpoint != "orders.example.rds.amazonaws.com" || first.Port != 5432 || first.AllocatedStorage != 200 || first.StorageType != "gp3" {
		t.Fatalf("unexpected endpoint or storage details: %+v", first)
	}
	if !first.MultiAZ || !first.Encrypted || first.PubliclyAccessible || first.VPCID != "vpc-123" {
		t.Fatalf("unexpected configuration details: %+v", first)
	}
	if len(first.SecurityGroups) != 1 || first.SecurityGroups[0] != "sg-123" || len(first.ParameterGroups) != 1 || first.CreatedAt == nil {
		t.Fatalf("missing related details: %+v", first)
	}
	if client.calls != 2 || len(client.markers) != 2 || client.markers[1] != "page-2" {
		t.Fatalf("pagination not followed: calls=%d markers=%v", client.calls, client.markers)
	}
}

func TestListRDSInstancesReturnsAPIError(t *testing.T) {
	wantErr := errors.New("access denied")
	client := &fakeRDSClient{err: wantErr}
	if _, err := listRDSInstances(context.Background(), client); !errors.Is(err, wantErr) {
		t.Fatalf("listRDSInstances() error = %v, want wrapped access denied", err)
	}
}

func TestRDSBrowserNavigationAndDetails(t *testing.T) {
	model := newRDSBrowserModel([]rdsInstanceInfo{{Identifier: "db-a"}, {Identifier: "db-b"}})
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(rdsBrowserModel)
	if model.selected != 1 {
		t.Fatalf("selected = %d, want 1", model.selected)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(rdsBrowserModel)
	if !model.details || !strings.Contains(model.View(), "db-b") {
		t.Fatalf("details view did not open for selected instance")
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(rdsBrowserModel)
	if model.details {
		t.Fatal("expected Esc to return to instance list")
	}
}
