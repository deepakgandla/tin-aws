package cli

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	tea "github.com/charmbracelet/bubbletea"
)

type fakeCloudWatchClient struct {
	pages []*cloudwatch.DescribeAlarmsOutput
	err error
	calls int
	tokens []string
	inputs []*cloudwatch.DescribeAlarmsInput
}

func (f *fakeCloudWatchClient) DescribeAlarms(_ context.Context, input *cloudwatch.DescribeAlarmsInput, _ ...func(*cloudwatch.Options)) (*cloudwatch.DescribeAlarmsOutput, error) {
	f.calls++
	f.inputs = append(f.inputs, input)
	f.tokens = append(f.tokens, aws.ToString(input.NextToken))
	if f.err != nil {
		return nil, f.err
	}
	return f.pages[f.calls-1], nil
}

func TestListCloudWatchAlarmsPaginatesAndMapsFields(t *testing.T) {
	threshold := 85.5
	client := &fakeCloudWatchClient{pages: []*cloudwatch.DescribeAlarmsOutput{
		{
			MetricAlarms: []types.MetricAlarm{{
				AlarmName: aws.String("high-cpu"),
				AlarmArn: aws.String("arn:aws:cloudwatch:ap-south-1:123456789012:alarm:high-cpu"),
				AlarmDescription: aws.String("CPU above threshold"),
				StateValue: types.StateValueAlarm,
				StateReason: aws.String("Threshold Crossed"),
				Namespace: aws.String("AWS/EC2"),
				MetricName: aws.String("CPUUtilization"),
				Statistic: types.StatisticAverage,
				Period: aws.Int32(300),
				EvaluationPeriods: aws.Int32(3),
				Threshold: &threshold,
				ComparisonOperator: types.ComparisonOperatorGreaterThanThreshold,
				TreatMissingData: aws.String("missing"),
				ActionsEnabled: aws.Bool(true),
				AlarmActions: []string{"arn:aws:sns:ap-south-1:123456789012:ops"},
				OKActions: []string{"arn:aws:sns:ap-south-1:123456789012:ok"},
				Dimensions: []types.Dimension{{Name: aws.String("InstanceId"), Value: aws.String("i-123")}},
			}},
			NextToken: aws.String("next-page"),
		},
		{MetricAlarms: []types.MetricAlarm{{AlarmName: aws.String("disk-space")}}},
	}}
	got, err := listCloudWatchAlarms(context.Background(), client)
	if err != nil {
		t.Fatalf("listCloudWatchAlarms() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d alarms, want 2", len(got))
	}
	first := got[0]
	if first.Name != "high-cpu" || first.State != "ALARM" || first.Namespace != "AWS/EC2" || first.MetricName != "CPUUtilization" {
		t.Fatalf("unexpected alarm identity: %+v", first)
	}
	if first.PeriodSeconds != 300 || first.EvaluationPeriods != 3 || first.Threshold == nil || *first.Threshold != threshold {
		t.Fatalf("unexpected alarm evaluation settings: %+v", first)
	}
	if !first.ActionsEnabled || len(first.AlarmActions) != 1 || len(first.OKActions) != 1 || len(first.Dimensions) != 1 || first.Dimensions[0] != "InstanceId=i-123" {
		t.Fatalf("unexpected alarm actions or dimensions: %+v", first)
	}
	if client.calls != 2 || len(client.tokens) != 2 || client.tokens[1] != "next-page" {
		t.Fatalf("pagination not followed: calls=%d tokens=%v", client.calls, client.tokens)
	}
	if len(client.inputs[0].AlarmTypes) != 1 || client.inputs[0].AlarmTypes[0] != types.AlarmTypeMetricAlarm {
		t.Fatalf("expected metric alarm filter, got %+v", client.inputs[0].AlarmTypes)
	}
}

func TestListCloudWatchAlarmsReturnsAPIError(t *testing.T) {
	wantErr := errors.New("access denied")
	client := &fakeCloudWatchClient{err: wantErr}
	if _, err := listCloudWatchAlarms(context.Background(), client); !errors.Is(err, wantErr) {
		t.Fatalf("listCloudWatchAlarms() error = %v, want wrapped access denied", err)
	}
}

func TestCloudWatchAlarmBrowserNavigationAndDetails(t *testing.T) {
	model := newCloudWatchAlarmBrowserModel([]cloudWatchAlarmInfo{{Name: "alarm-a"}, {Name: "alarm-b"}})
	updated, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = updated.(cloudWatchAlarmBrowserModel)
	if model.selected != 1 {
		t.Fatalf("selected = %d, want 1", model.selected)
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEnter})
	model = updated.(cloudWatchAlarmBrowserModel)
	if !model.details || !strings.Contains(model.View(), "alarm-b") {
		t.Fatal("details view did not open for selected alarm")
	}
	updated, _ = model.Update(tea.KeyMsg{Type: tea.KeyEsc})
	model = updated.(cloudWatchAlarmBrowserModel)
	if model.details {
		t.Fatal("expected Esc to return to alarm list")
	}
}

func TestFormatAlarmThreshold(t *testing.T) {
	value := 90.25
	if got := formatAlarmThreshold(&value); got != "90.25" {
		t.Fatalf("formatAlarmThreshold() = %q, want 90.25", got)
	}
	if got := formatAlarmThreshold(nil); got != "-" {
		t.Fatalf("formatAlarmThreshold(nil) = %q, want -", got)
	}
}
