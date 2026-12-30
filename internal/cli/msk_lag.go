package cli

import (
	"fmt"

	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
	"github.com/twmb/franz-go/pkg/kadm"
)

type mskConsumerLagInfo struct {
	Group string `json:"group"`
	State string `json:"state,omitempty"`
	TotalLag int64 `json:"total_lag"`
	Partitions []mskPartitionLagInfo `json:"partitions"`
}

type mskPartitionLagInfo struct {
	Topic string `json:"topic"`
	Partition int32 `json:"partition"`
	MemberID string `json:"member_id,omitempty"`
	CommittedOffset int64 `json:"committed_offset"`
	LogEndOffset int64 `json:"log_end_offset"`
	Lag int64 `json:"lag"`
	Error string `json:"error,omitempty"`
}

func newMSKConsumerGroupLagCommand(settings *config.Config, auth, username *string) *cobra.Command {
	cmd := &cobra.Command{
		Use: "lag CLUSTER_ARN GROUP_ID",
		Short: "Calculate per-partition and total consumer group lag",
		Long: "Calculates lag as the Kafka log end offset minus the group's committed offset. Requires Kafka DescribeGroup, ReadData and DescribeTopic permissions in addition to kafka:GetBootstrapBrokers.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			admin, closeClient, err := newMSKKafkaAdmin(cmd.Context(), *settings, args[0], *auth, *username)
			if err != nil { return fmt.Errorf("connect to MSK Kafka API: %w", err) }
			defer closeClient()
			lags, err := admin.Lag(cmd.Context(), args[1])
			if err != nil { return fmt.Errorf("calculate consumer group lag: %w", err) }
			group, ok := lags[args[1]]
			if !ok { return fmt.Errorf("consumer group %q was not returned", args[1]) }
			if err := group.Error(); err != nil { return fmt.Errorf("calculate consumer group lag: %w", err) }
			return renderMSKConsumerLag(cmd, settings.Output, mapMSKConsumerLag(group))
		},
	}
	return cmd
}

func mapMSKConsumerLag(group kadm.DescribedGroupLag) mskConsumerLagInfo {
	info := mskConsumerLagInfo{Group: group.Group, State: group.State, TotalLag: group.Lag.Total(), Partitions: make([]mskPartitionLagInfo, 0)}
	for _, partition := range group.Lag.Sorted() {
		item := mskPartitionLagInfo{
			Topic: partition.Topic,
			Partition: partition.Partition,
			CommittedOffset: partition.Commit.At,
			LogEndOffset: partition.End.Offset,
			Lag: partition.Lag,
		}
		if partition.Member != nil { item.MemberID = partition.Member.MemberID }
		if partition.Err != nil { item.Error = partition.Err.Error() }
		info.Partitions = append(info.Partitions, item)
	}
	return info
}

func renderMSKConsumerLag(cmd *cobra.Command, format string, info mskConsumerLagInfo) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), info) }
	rows := make([][]string, 0, len(info.Partitions)+1)
	for _, item := range info.Partitions {
		commit := "not committed"
		if item.CommittedOffset >= 0 { commit = fmt.Sprintf("%d", item.CommittedOffset) }
		end := fmt.Sprintf("%d", item.LogEndOffset)
		lag := fmt.Sprintf("%d", item.Lag)
		if item.Lag < 0 { lag = "unknown" }
		if item.Error != "" { lag = "ERROR: " + item.Error }
		rows = append(rows, []string{item.Topic, fmt.Sprintf("%d", item.Partition), item.MemberID, commit, end, lag})
	}
	rows = append(rows, []string{"TOTAL", "", "", "", "", fmt.Sprintf("%d", info.TotalLag)})
	if len(info.Partitions) == 0 { rows = append(rows, []string{"No committed or assigned partitions", "", "", "", "", ""}) }
	return output.Table(cmd.OutOrStdout(), []string{"TOPIC", "PARTITION", "MEMBER", "COMMITTED", "LOG END", "LAG"}, rows)
}
