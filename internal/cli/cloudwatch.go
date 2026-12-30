package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatch/types"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type cloudWatchDescribeAlarmsAPI interface {
	DescribeAlarms(context.Context, *cloudwatch.DescribeAlarmsInput, ...func(*cloudwatch.Options)) (*cloudwatch.DescribeAlarmsOutput, error)
}

type cloudWatchAlarmInfo struct {
	Name               string   `json:"name"`
	ARN                string   `json:"arn,omitempty"`
	Description        string   `json:"description,omitempty"`
	State              string   `json:"state"`
	StateReason        string   `json:"state_reason,omitempty"`
	Namespace          string   `json:"namespace,omitempty"`
	MetricName         string   `json:"metric_name,omitempty"`
	Statistic          string   `json:"statistic,omitempty"`
	PeriodSeconds      int32    `json:"period_seconds,omitempty"`
	EvaluationPeriods  int32    `json:"evaluation_periods,omitempty"`
	Threshold          *float64 `json:"threshold,omitempty"`
	ComparisonOperator string   `json:"comparison_operator,omitempty"`
	TreatMissingData   string   `json:"treat_missing_data,omitempty"`
	ActionsEnabled     bool     `json:"actions_enabled"`
	AlarmActions       []string `json:"alarm_actions,omitempty"`
	OKActions          []string `json:"ok_actions,omitempty"`
	Dimensions         []string `json:"dimensions,omitempty"`
}

func newCloudWatchCommand(settings *config.Config) *cobra.Command {
	cmd := &cobra.Command{Use: "cloudwatch", Short: "Inspect Amazon CloudWatch resources"}
	cmd.AddCommand(&cobra.Command{
		Use:   "alarms",
		Short: "Browse CloudWatch metric alarms and inspect their configuration",
		Long:  "Lists CloudWatch metric alarms in the selected AWS region. In an interactive terminal, use the arrow keys and Enter to inspect an alarm. Requires cloudwatch:DescribeAlarms.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil {
				return err
			}
			if cfg.Region == "" {
				return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")
			}
			client := cloudwatch.NewFromConfig(cfg)
			alarms, err := listCloudWatchAlarms(cmd.Context(), client)
			if err != nil {
				return apperr.Wrap("list CloudWatch alarms", err)
			}
			if settings.Output == "json" || !isInteractiveTerminal() {
				return renderCloudWatchAlarms(cmd, settings.Output, alarms)
			}
			program := tea.NewProgram(newCloudWatchAlarmBrowserModel(alarms), tea.WithAltScreen(), tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.OutOrStdout()))
			_, err = program.Run()
			return err
		},
	})
	cmd.AddCommand(newCloudWatchLogGroupsCommand(settings))
	cmd.AddCommand(newCloudWatchLogEventsCommand(settings))
	cmd.AddCommand(newCloudWatchInsightsCommand(settings))
	return cmd
}

func listCloudWatchAlarms(ctx context.Context, client cloudWatchDescribeAlarmsAPI) ([]cloudWatchAlarmInfo, error) {
	input := &cloudwatch.DescribeAlarmsInput{
		AlarmTypes: []types.AlarmType{types.AlarmTypeMetricAlarm},
		MaxRecords: aws.Int32(100),
	}
	alarms := make([]cloudWatchAlarmInfo, 0)
	for {
		page, err := client.DescribeAlarms(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("describe metric alarms: %w", err)
		}
		for _, alarm := range page.MetricAlarms {
			info := cloudWatchAlarmInfo{
				Name: aws.ToString(alarm.AlarmName),
				ARN: aws.ToString(alarm.AlarmArn),
				Description: aws.ToString(alarm.AlarmDescription),
				State: string(alarm.StateValue),
				StateReason: aws.ToString(alarm.StateReason),
				Namespace: aws.ToString(alarm.Namespace),
				MetricName: aws.ToString(alarm.MetricName),
				Statistic: string(alarm.Statistic),
				PeriodSeconds: aws.ToInt32(alarm.Period),
				EvaluationPeriods: aws.ToInt32(alarm.EvaluationPeriods),
				Threshold: alarm.Threshold,
				ComparisonOperator: string(alarm.ComparisonOperator),
				TreatMissingData: aws.ToString(alarm.TreatMissingData),
				ActionsEnabled: aws.ToBool(alarm.ActionsEnabled),
				AlarmActions: append([]string(nil), alarm.AlarmActions...),
				OKActions: append([]string(nil), alarm.OKActions...),
			}
			for _, dimension := range alarm.Dimensions {
				info.Dimensions = append(info.Dimensions, fmt.Sprintf("%s=%s", aws.ToString(dimension.Name), aws.ToString(dimension.Value)))
			}
			alarms = append(alarms, info)
		}
		if page.NextToken == nil || aws.ToString(page.NextToken) == "" {
			break
		}
		input.NextToken = page.NextToken
	}
	return alarms, nil
}

func renderCloudWatchAlarms(cmd *cobra.Command, format string, alarms []cloudWatchAlarmInfo) error {
	if format == "json" {
		return output.JSON(cmd.OutOrStdout(), alarms)
	}
	rows := make([][]string, 0, len(alarms))
	for _, alarm := range alarms {
		rows = append(rows, []string{alarm.Name, alarm.State, alarm.Namespace, alarm.MetricName, fmt.Sprintf("%d", alarm.PeriodSeconds), fmt.Sprintf("%d", alarm.EvaluationPeriods), formatAlarmThreshold(alarm.Threshold)})
	}
	return output.Table(cmd.OutOrStdout(), []string{"ALARM", "STATE", "NAMESPACE", "METRIC", "PERIOD", "EVAL PERIODS", "THRESHOLD"}, rows)
}

func formatAlarmThreshold(value *float64) string {
	if value == nil {
		return "-"
	}
	return fmt.Sprintf("%g", *value)
}

func cloudWatchAlarmDimensions(values []string) string {
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ", ")
}
