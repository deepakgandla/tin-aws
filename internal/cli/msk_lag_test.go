package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/twmb/franz-go/pkg/kadm"
)

func TestMapMSKConsumerLag(t *testing.T) {
	member := &kadm.DescribedGroupMember{MemberID: "member-1"}
	group := kadm.DescribedGroupLag{
		Group: "orders-consumer",
		State: "Stable",
		Lag: kadm.GroupLag{
			"orders": {
				0: {Topic: "orders", Partition: 0, Member: member, Commit: kadm.Offset{Topic: "orders", Partition: 0, At: 120}, End: kadm.ListedOffset{Topic: "orders", Partition: 0, Offset: 150}, Lag: 30},
				1: {Topic: "orders", Partition: 1, Commit: kadm.Offset{Topic: "orders", Partition: 1, At: -1}, End: kadm.ListedOffset{Topic: "orders", Partition: 1, Offset: 50}, Lag: 50},
			},
		},
	}
	got := mapMSKConsumerLag(group)
	if got.Group != "orders-consumer" || got.State != "Stable" || got.TotalLag != 80 || len(got.Partitions) != 2 {
		t.Fatalf("unexpected group lag mapping: %+v", got)
	}
	if got.Partitions[0].MemberID != "member-1" || got.Partitions[0].CommittedOffset != 120 || got.Partitions[0].LogEndOffset != 150 || got.Partitions[0].Lag != 30 {
		t.Fatalf("unexpected first partition mapping: %+v", got.Partitions[0])
	}
	if got.Partitions[1].CommittedOffset != -1 || got.Partitions[1].Lag != 50 {
		t.Fatalf("unexpected uncommitted partition mapping: %+v", got.Partitions[1])
	}
}

func TestRenderMSKConsumerLagJSONAndTable(t *testing.T) {
	info := mskConsumerLagInfo{
		Group: "orders-consumer",
		TotalLag: 12,
		Partitions: []mskPartitionLagInfo{{Topic: "orders", Partition: 0, CommittedOffset: 8, LogEndOffset: 20, Lag: 12}},
	}
	cmd := &cobra.Command{}
	var jsonOut bytes.Buffer
	cmd.SetOut(&jsonOut)
	if err := renderMSKConsumerLag(cmd, "json", info); err != nil { t.Fatal(err) }
	if !strings.Contains(jsonOut.String(), `"total_lag": 12`) { t.Fatalf("unexpected JSON output: %s", jsonOut.String()) }

	var tableOut bytes.Buffer
	cmd.SetOut(&tableOut)
	if err := renderMSKConsumerLag(cmd, "table", info); err != nil { t.Fatal(err) }
	for _, want := range []string{"orders-consumer", "orders", "COMMITTED", "LOG END", "12"} {
		if !strings.Contains(tableOut.String(), want) { t.Fatalf("table output missing %q: %s", want, tableOut.String()) }
	}
}
