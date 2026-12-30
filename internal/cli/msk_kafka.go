package cli

import (
	"context"
	"crypto/tls"
	"fmt"
	"os"
	"strings"
	"time"

	awsSDK "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafka"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	mskaws "github.com/twmb/franz-go/pkg/sasl/aws"
	"github.com/twmb/franz-go/pkg/sasl/scram"
)

const kafkaPasswordEnv = "TIN_AWS_KAFKA_PASSWORD"

type mskBootstrapAPI interface {
	GetBootstrapBrokers(context.Context, *kafka.GetBootstrapBrokersInput, ...func(*kafka.Options)) (*kafka.GetBootstrapBrokersOutput, error)
}

type mskTopicInfo struct {
	Name string `json:"name"`
	Partitions int `json:"partitions"`
	ReplicationFactor int `json:"replication_factor"`
	Internal bool `json:"internal"`
	OfflinePartitions int `json:"offline_partitions"`
}

type mskGroupInfo struct {
	Group string `json:"group"`
	State string `json:"state,omitempty"`
	ProtocolType string `json:"protocol_type,omitempty"`
	GroupType string `json:"group_type,omitempty"`
	Coordinator int32 `json:"coordinator"`
}

type mskGroupMemberInfo struct {
	MemberID string `json:"member_id"`
	InstanceID string `json:"instance_id,omitempty"`
	ClientID string `json:"client_id,omitempty"`
	ClientHost string `json:"client_host,omitempty"`
}

type mskGroupDetailInfo struct {
	Group string `json:"group"`
	State string `json:"state"`
	ProtocolType string `json:"protocol_type"`
	Protocol string `json:"protocol,omitempty"`
	CoordinatorID int32 `json:"coordinator_id"`
	MemberCount int `json:"member_count"`
	Members []mskGroupMemberInfo `json:"members,omitempty"`
}

func addMSKKafkaAuthFlags(cmd *cobra.Command, auth, username *string) {
	cmd.PersistentFlags().StringVar(auth, "auth", "iam", "Kafka authentication: iam, scram-sha-512, or scram-sha-256")
	cmd.PersistentFlags().StringVar(username, "username", "", "SASL/SCRAM username (password is read from TIN_AWS_KAFKA_PASSWORD)")
}

func newMSKTopicsCommand(settings *config.Config) *cobra.Command {
	var auth, username string
	cmd := &cobra.Command{
		Use: "topics CLUSTER_ARN",
		Short: "List Kafka topics and partition health for an MSK cluster",
		Long: "Uses the Kafka metadata API over the cluster's IAM or SCRAM bootstrap endpoint. Requires kafka:GetBootstrapBrokers and Kafka cluster DescribeTopic permissions.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			admin, closeClient, err := newMSKKafkaAdmin(cmd.Context(), *settings, args[0], auth, username)
			if err != nil { return apperr.Wrap("connect to MSK Kafka API", err) }
			defer closeClient()
			details, err := admin.ListTopics(cmd.Context())
			if err != nil { return apperr.Wrap("list Kafka topics", err) }
			if err := details.Error(); err != nil { return apperr.Wrap("read Kafka topic metadata", err) }
			return renderMSKTopics(cmd, settings.Output, mapMSKTopics(details))
		},
	}
	addMSKKafkaAuthFlags(cmd, &auth, &username)
	return cmd
}

func newMSKConsumerGroupsCommand(settings *config.Config) *cobra.Command {
	var auth, username string
	cmd := &cobra.Command{
		Use: "consumer-groups CLUSTER_ARN",
		Short: "List Kafka consumer groups for an MSK cluster",
		Long: "Lists Kafka consumer groups and their state through the Kafka protocol. Requires kafka:GetBootstrapBrokers and Kafka cluster DescribeGroup permissions.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			admin, closeClient, err := newMSKKafkaAdmin(cmd.Context(), *settings, args[0], auth, username)
			if err != nil { return apperr.Wrap("connect to MSK Kafka API", err) }
			defer closeClient()
			groups, err := admin.ListGroups(cmd.Context())
			if err != nil { return apperr.Wrap("list Kafka consumer groups", err) }
			return renderMSKGroups(cmd, settings.Output, mapMSKGroups(groups))
		},
	}
	addMSKKafkaAuthFlags(cmd, &auth, &username)
	describe := &cobra.Command{
		Use: "describe CLUSTER_ARN GROUP_ID",
		Short: "Describe a Kafka consumer group and its members",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			admin, closeClient, err := newMSKKafkaAdmin(cmd.Context(), *settings, args[0], auth, username)
			if err != nil { return apperr.Wrap("connect to MSK Kafka API", err) }
			defer closeClient()
			groups, err := admin.DescribeGroups(cmd.Context(), args[1])
			if err != nil { return apperr.Wrap("describe Kafka consumer group", err) }
			group, ok := groups[args[1]]
			if !ok { return fmt.Errorf("consumer group %q was not returned", args[1]) }
			if group.Err != nil { return apperr.Wrap("describe Kafka consumer group", group.Err) }
			return renderMSKGroupDetail(cmd, settings.Output, mapMSKGroupDetail(group))
		},
	}
	cmd.AddCommand(describe)
	addMSKKafkaAuthFlags(cmd, &auth, &username)
	return cmd
}

func newMSKKafkaAdmin(ctx context.Context, settings config.Config, arn, auth, username string) (*kadm.Client, func(), error) {
	if auth != "iam" && auth != "scram-sha-512" && auth != "scram-sha-256" {
		return nil, nil, fmt.Errorf("unsupported Kafka auth %q; use iam, scram-sha-512, or scram-sha-256", auth)
	}
	cfg, err := loadAWSConfig(ctx, settings)
	if err != nil { return nil, nil, err }
	if cfg.Region == "" { return nil, nil, fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
	brokers, err := getMSKBootstrapBrokers(ctx, kafka.NewFromConfig(cfg), arn, auth)
	if err != nil { return nil, nil, err }
	if len(brokers) == 0 { return nil, nil, fmt.Errorf("MSK returned no bootstrap brokers for %s authentication", auth) }

	opts := []kgo.Opt{
		kgo.SeedBrokers(brokers...),
		kgo.DialTimeout(10 * time.Second),
		kgo.RequestTimeoutOverhead(10 * time.Second),
		kgo.DialTLSConfig(&tls.Config{MinVersion: tls.VersionTLS12}),
	}
	switch auth {
	case "iam":
		opts = append(opts, kgo.SASL(mskaws.ManagedStreamingIAM(func(ctx context.Context) (mskaws.Auth, error) {
			credentials, err := cfg.Credentials.Retrieve(ctx)
			if err != nil { return mskaws.Auth{}, fmt.Errorf("retrieve AWS credentials for MSK IAM: %w", err) }
			return mskaws.Auth{AccessKey: credentials.AccessKeyID, SecretKey: credentials.SecretAccessKey, SessionToken: credentials.SessionToken}, nil
		})))
	case "scram-sha-512", "scram-sha-256":
		password := os.Getenv(kafkaPasswordEnv)
		if username == "" || password == "" {
			return nil, nil, fmt.Errorf("SASL/SCRAM requires --username and the %s environment variable", kafkaPasswordEnv)
		}
		if auth == "scram-sha-512" {
			opts = append(opts, kgo.SASL(scram.Auth{User: username, Pass: password}.AsSha512Mechanism()))
		} else {
			opts = append(opts, kgo.SASL(scram.Auth{User: username, Pass: password}.AsSha256Mechanism()))
		}
	}
	client, err := kgo.NewClient(opts...)
	if err != nil { return nil, nil, fmt.Errorf("create Kafka client: %w", err) }
	return kadm.NewClient(client), client.Close, nil
}

func getMSKBootstrapBrokers(ctx context.Context, client mskBootstrapAPI, arn, auth string) ([]string, error) {
	result, err := client.GetBootstrapBrokers(ctx, &kafka.GetBootstrapBrokersInput{ClusterArn: awsSDK.String(arn)})
	if err != nil { return nil, fmt.Errorf("get MSK bootstrap brokers: %w", err) }
	if result == nil { return nil, fmt.Errorf("MSK returned an empty bootstrap broker response") }
	var raw string
	switch auth {
	case "iam": raw = awsSDK.ToString(result.BootstrapBrokerStringSaslIam)
	case "scram-sha-512", "scram-sha-256": raw = awsSDK.ToString(result.BootstrapBrokerStringSaslScram)
	}
	if strings.TrimSpace(raw) == "" { return nil, fmt.Errorf("cluster does not expose a bootstrap endpoint for %s authentication", auth) }
	return strings.Split(strings.ReplaceAll(raw, " ", ","), ","), nil
}

func mapMSKTopics(details kadm.TopicDetails) []mskTopicInfo {
	items := make([]mskTopicInfo, 0, len(details))
	for _, topic := range details.Sorted() {
		info := mskTopicInfo{Name: topic.Topic, Partitions: len(topic.Partitions), ReplicationFactor: topic.Partitions.NumReplicas(), Internal: topic.IsInternal}
		for _, partition := range topic.Partitions.Sorted() { if len(partition.OfflineReplicas) > 0 { info.OfflinePartitions++ } }
		items = append(items, info)
	}
	return items
}

func mapMSKGroups(groups kadm.ListedGroups) []mskGroupInfo {
	items := make([]mskGroupInfo, 0, len(groups))
	for _, group := range groups.Sorted() {
		items = append(items, mskGroupInfo{Group: group.Group, State: group.State, ProtocolType: group.ProtocolType, GroupType: group.GroupType, Coordinator: group.Coordinator})
	}
	return items
}

func mapMSKGroupDetail(group kadm.DescribedGroup) mskGroupDetailInfo {
	info := mskGroupDetailInfo{Group: group.Group, State: group.State, ProtocolType: group.ProtocolType, Protocol: group.Protocol, CoordinatorID: group.Coordinator.NodeID, MemberCount: len(group.Members)}
	for _, member := range group.Members {
		item := mskGroupMemberInfo{MemberID: member.MemberID, ClientID: member.ClientID, ClientHost: member.ClientHost}
		if member.InstanceID != nil { item.InstanceID = *member.InstanceID }
		info.Members = append(info.Members, item)
	}
	return info
}

func renderMSKTopics(cmd *cobra.Command, format string, items []mskTopicInfo) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), items) }
	rows := make([][]string, 0, len(items))
	for _, item := range items { rows = append(rows, []string{item.Name, fmt.Sprintf("%d", item.Partitions), fmt.Sprintf("%d", item.ReplicationFactor), fmt.Sprintf("%d", item.OfflinePartitions), yesNo(item.Internal)}) }
	return output.Table(cmd.OutOrStdout(), []string{"TOPIC", "PARTITIONS", "REPLICATION", "OFFLINE", "INTERNAL"}, rows)
}

func renderMSKGroups(cmd *cobra.Command, format string, items []mskGroupInfo) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), items) }
	rows := make([][]string, 0, len(items))
	for _, item := range items { rows = append(rows, []string{item.Group, item.State, item.ProtocolType, item.GroupType, fmt.Sprintf("%d", item.Coordinator)}) }
	return output.Table(cmd.OutOrStdout(), []string{"GROUP", "STATE", "PROTOCOL", "TYPE", "COORDINATOR"}, rows)
}

func renderMSKGroupDetail(cmd *cobra.Command, format string, info mskGroupDetailInfo) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), info) }
	rows := [][]string{{"Group", info.Group}, {"State", info.State}, {"Protocol type", info.ProtocolType}, {"Protocol", info.Protocol}, {"Coordinator ID", fmt.Sprintf("%d", info.CoordinatorID)}, {"Members", fmt.Sprintf("%d", info.MemberCount)}}
	for i, member := range info.Members {
		rows = append(rows, []string{fmt.Sprintf("Member %d", i+1), fmt.Sprintf("%s | client=%s | host=%s", member.MemberID, member.ClientID, member.ClientHost)})
	}
	return output.Table(cmd.OutOrStdout(), []string{"SETTING", "VALUE"}, rows)
}
