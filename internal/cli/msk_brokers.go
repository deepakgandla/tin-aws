package cli

import (
	"context"
	"fmt"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafka"
	"github.com/aws/aws-sdk-go-v2/service/kafka/types"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type mskListNodesAPI interface {
	ListNodes(context.Context, *kafka.ListNodesInput, ...func(*kafka.Options)) (*kafka.ListNodesOutput, error)
}

type mskBrokerInfo struct {
	BrokerID       float64  `json:"broker_id"`
	NodeARN        string   `json:"node_arn"`
	InstanceType   string   `json:"instance_type,omitempty"`
	PrivateIP      string   `json:"private_ip,omitempty"`
	SubnetID       string   `json:"subnet_id,omitempty"`
	NetworkInterfaceID string `json:"network_interface_id,omitempty"`
	KafkaVersion   string   `json:"kafka_version,omitempty"`
	Endpoints      []string `json:"endpoints,omitempty"`
	AddedToCluster string   `json:"added_to_cluster,omitempty"`
}

func newMSKBrokersCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{
		Use: "brokers CLUSTER_ARN",
		Short: "List broker nodes and their network endpoints for an MSK cluster",
		Long: "Lists broker IDs, instance types, private IPs, subnets, ENIs, Kafka versions and client endpoints. Requires kafka:ListNodes.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil { return err }
			if cfg.Region == "" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
			items, err := listMSKBrokers(cmd.Context(), kafka.NewFromConfig(cfg), args[0])
			if err != nil { return apperr.Wrap("list MSK brokers", err) }
			return renderMSKBrokers(cmd, settings.Output, items)
		},
	}
}

func listMSKBrokers(ctx context.Context, client mskListNodesAPI, arn string) ([]mskBrokerInfo, error) {
	input := &kafka.ListNodesInput{ClusterArn: aws.String(arn), MaxResults: aws.Int32(100)}
	items := make([]mskBrokerInfo, 0)
	seen := map[string]bool{}
	for {
		page, err := client.ListNodes(ctx, input)
		if err != nil { return nil, fmt.Errorf("list nodes: %w", err) }
		for _, node := range page.NodeInfoList {
			if node.NodeType != types.NodeTypeBroker || node.BrokerNodeInfo == nil { continue }
			broker := node.BrokerNodeInfo
			item := mskBrokerInfo{
				NodeARN: aws.ToString(node.NodeARN),
				InstanceType: aws.ToString(node.InstanceType),
				PrivateIP: aws.ToString(broker.ClientVpcIpAddress),
				SubnetID: aws.ToString(broker.ClientSubnet),
				NetworkInterfaceID: aws.ToString(broker.AttachedENIId),
				Endpoints: append([]string(nil), broker.Endpoints...),
				AddedToCluster: aws.ToString(node.AddedToClusterTime),
			}
			if broker.BrokerId != nil { item.BrokerID = *broker.BrokerId }
			if broker.CurrentBrokerSoftwareInfo != nil { item.KafkaVersion = aws.ToString(broker.CurrentBrokerSoftwareInfo.KafkaVersion) }
			items = append(items, item)
		}
		token := aws.ToString(page.NextToken)
		if token == "" { break }
		if seen[token] { return nil, fmt.Errorf("MSK ListNodes returned a repeated next token") }
		seen[token] = true
		input.NextToken = aws.String(token)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].BrokerID < items[j].BrokerID })
	return items, nil
}

func renderMSKBrokers(cmd *cobra.Command, format string, items []mskBrokerInfo) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), items) }
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		rows = append(rows, []string{
			fmt.Sprintf("%.0f", item.BrokerID), item.InstanceType, item.PrivateIP,
			item.SubnetID, item.NetworkInterfaceID, item.KafkaVersion,
			joinValues(item.Endpoints), item.NodeARN,
		})
	}
	return output.Table(cmd.OutOrStdout(),
		[]string{"BROKER", "INSTANCE TYPE", "PRIVATE IP", "SUBNET", "ENI", "KAFKA", "ENDPOINTS", "NODE ARN"}, rows)
}
