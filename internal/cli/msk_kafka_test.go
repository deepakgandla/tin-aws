package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafka"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

type fakeMSKBootstrap struct {
	result *kafka.GetBootstrapBrokersOutput
	err error
	arn string
}

func (f *fakeMSKBootstrap) GetBootstrapBrokers(_ context.Context, in *kafka.GetBootstrapBrokersInput, _ ...func(*kafka.Options)) (*kafka.GetBootstrapBrokersOutput, error) {
	f.arn = aws.ToString(in.ClusterArn)
	return f.result, f.err
}

func TestGetMSKBootstrapBrokersSelectsAuthEndpoint(t *testing.T) {
	client := &fakeMSKBootstrap{result: &kafka.GetBootstrapBrokersOutput{
		BootstrapBrokerStringSaslIam: aws.String("b-1:9098,b-2:9098"),
		BootstrapBrokerStringSaslScram: aws.String("b-1:9096,b-2:9096"),
	}}
	iam, err := getMSKBootstrapBrokers(context.Background(), client, "arn:cluster", "iam")
	if err != nil { t.Fatal(err) }
	if len(iam) != 2 || iam[0] != "b-1:9098" || client.arn != "arn:cluster" { t.Fatalf("unexpected IAM brokers: %+v", iam) }
	scram, err := getMSKBootstrapBrokers(context.Background(), client, "arn:cluster", "scram-sha-512")
	if err != nil { t.Fatal(err) }
	if len(scram) != 2 || scram[0] != "b-1:9096" { t.Fatalf("unexpected SCRAM brokers: %+v", scram) }
}

func TestGetMSKBootstrapBrokersHandlesMissingEndpointAndAPIError(t *testing.T) {
	if _, err := getMSKBootstrapBrokers(context.Background(), &fakeMSKBootstrap{}, "arn:cluster", "iam"); err == nil { t.Fatal("expected missing endpoint error") }
	if _, err := getMSKBootstrapBrokers(context.Background(), &fakeMSKBootstrap{err: errors.New("denied")}, "arn:cluster", "iam"); err == nil { t.Fatal("expected API error") }
}

func TestMapMSKTopics(t *testing.T) {
	details := kadm.TopicDetails{
		"events": {Topic: "events", Partitions: kadm.PartitionDetails{
			0: {Topic: "events", Partition: 0, Replicas: []int32{1, 2, 3}, OfflineReplicas: []int32{}},
			1: {Topic: "events", Partition: 1, Replicas: []int32{1, 2, 3}, OfflineReplicas: []int32{3}},
		}},
		"__consumer_offsets": {Topic: "__consumer_offsets", IsInternal: true, Partitions: kadm.PartitionDetails{0: {Topic: "__consumer_offsets", Partition: 0, Replicas: []int32{1, 2}}}},
	}
	got := mapMSKTopics(details)
	if len(got) != 2 || got[0].Name != "__consumer_offsets" || !got[0].Internal { t.Fatalf("unexpected topic ordering/mapping: %+v", got) }
	events := got[1]
	if events.Partitions != 2 || events.ReplicationFactor != 3 || events.OfflinePartitions != 1 { t.Fatalf("unexpected topic details: %+v", events) }
}

func TestMapMSKGroupsAndDetails(t *testing.T) {
	listed := kadm.ListedGroups{
		"group-b": {Group: "group-b", State: "Stable", ProtocolType: "consumer", GroupType: "classic", Coordinator: 2},
		"group-a": {Group: "group-a", State: "Empty", ProtocolType: "consumer", Coordinator: 1},
	}
	got := mapMSKGroups(listed)
	if len(got) != 2 || got[0].Group != "group-a" || got[1].GroupType != "classic" { t.Fatalf("unexpected groups: %+v", got) }

	instance := "consumer-instance-1"
	detail := mapMSKGroupDetail(kadm.DescribedGroup{
		Group: "group-b", State: "Stable", ProtocolType: "consumer", Protocol: "range",
		Coordinator: kgo.BrokerMetadata{NodeID: 2},
		Members: []kadm.DescribedGroupMember{{MemberID: "member-1", InstanceID: &instance, ClientID: "app", ClientHost: "/10.0.0.5"}},
	})
	if detail.MemberCount != 1 || detail.CoordinatorID != 2 || detail.Members[0].InstanceID != instance || detail.Protocol != "range" { t.Fatalf("unexpected group detail: %+v", detail) }
}
