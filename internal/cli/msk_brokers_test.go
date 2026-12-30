package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafka"
	"github.com/aws/aws-sdk-go-v2/service/kafka/types"
)

type fakeMSKNodes struct {
	pages []*kafka.ListNodesOutput
	inputs []*kafka.ListNodesInput
	err error
	calls int
}

func (f *fakeMSKNodes) ListNodes(_ context.Context, in *kafka.ListNodesInput, _ ...func(*kafka.Options)) (*kafka.ListNodesOutput, error) {
	copy := *in
	f.inputs = append(f.inputs, &copy)
	if f.err != nil { return nil, f.err }
	page := f.pages[f.calls]
	f.calls++
	return page, nil
}

func TestListMSKBrokersPaginatesMapsAndSorts(t *testing.T) {
	client := &fakeMSKNodes{pages: []*kafka.ListNodesOutput{
		{NodeInfoList: []types.NodeInfo{
			{NodeType: types.NodeTypeBroker, NodeARN: aws.String("arn:node:2"), InstanceType: aws.String("kafka.m5.large"), BrokerNodeInfo: &types.BrokerNodeInfo{BrokerId: aws.Float64(2), ClientVpcIpAddress: aws.String("10.0.0.2"), ClientSubnet: aws.String("subnet-b"), AttachedENIId: aws.String("eni-b"), Endpoints: []string{"b-2.example:9098"}, CurrentBrokerSoftwareInfo: &types.BrokerSoftwareInfo{KafkaVersion: aws.String("3.6.0")}}},
			{NodeType: types.NodeTypeBroker, NodeARN: aws.String("arn:node:1"), InstanceType: aws.String("kafka.m5.large"), BrokerNodeInfo: &types.BrokerNodeInfo{BrokerId: aws.Float64(1), ClientVpcIpAddress: aws.String("10.0.0.1"), ClientSubnet: aws.String("subnet-a"), AttachedENIId: aws.String("eni-a"), Endpoints: []string{"b-1.example:9098"}, CurrentBrokerSoftwareInfo: &types.BrokerSoftwareInfo{KafkaVersion: aws.String("3.6.0")}}},
		}, NextToken: aws.String("next")},
		{NodeInfoList: []types.NodeInfo{{NodeType: types.NodeTypeBroker, NodeARN: aws.String("arn:node:3"), BrokerNodeInfo: &types.BrokerNodeInfo{BrokerId: aws.Float64(3)}}}},
	}}
	got, err := listMSKBrokers(context.Background(), client, "arn:cluster")
	if err != nil { t.Fatal(err) }
	if len(got) != 3 || got[0].BrokerID != 1 || got[1].BrokerID != 2 || got[2].BrokerID != 3 { t.Fatalf("unexpected sorted brokers: %+v", got) }
	if got[0].PrivateIP != "10.0.0.1" || got[0].SubnetID != "subnet-a" || got[0].NetworkInterfaceID != "eni-a" || got[0].KafkaVersion != "3.6.0" || len(got[0].Endpoints) != 1 { t.Fatalf("unexpected broker mapping: %+v", got[0]) }
	if aws.ToString(client.inputs[0].ClusterArn) != "arn:cluster" || aws.ToInt32(client.inputs[0].MaxResults) != 100 || aws.ToString(client.inputs[1].NextToken) != "next" { t.Fatalf("unexpected request pagination: %+v", client.inputs) }
}

func TestListMSKBrokersSkipsNonBrokerNodes(t *testing.T) {
	client := &fakeMSKNodes{pages: []*kafka.ListNodesOutput{{NodeInfoList: []types.NodeInfo{
		{NodeType: types.NodeTypeBroker},
		{NodeType: types.NodeTypeBroker, BrokerNodeInfo: &types.BrokerNodeInfo{BrokerId: aws.Float64(1)}},
	}}}}
	got, err := listMSKBrokers(context.Background(), client, "arn:cluster")
	if err != nil { t.Fatal(err) }
	if len(got) != 1 { t.Fatalf("expected only broker nodes, got %+v", got) }
}

func TestListMSKBrokersRejectsRepeatedToken(t *testing.T) {
	client := &fakeMSKNodes{pages: []*kafka.ListNodesOutput{{NextToken: aws.String("again")}, {NextToken: aws.String("again")}}}
	if _, err := listMSKBrokers(context.Background(), client, "arn:cluster"); err == nil { t.Fatal("expected repeated token error") }
}

func TestListMSKBrokersReturnsAPIError(t *testing.T) {
	client := &fakeMSKNodes{err: errors.New("access denied")}
	if _, err := listMSKBrokers(context.Background(), client, "arn:cluster"); err == nil { t.Fatal("expected API error") }
}
