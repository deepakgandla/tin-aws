package cli

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type cloudWatchAlarmBrowserModel struct {
	alarms  []cloudWatchAlarmInfo
	selected int
	details  bool
	height   int
}

var (
	cloudWatchSelectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#2563EB")).Bold(true).Padding(0, 1)
	cloudWatchTitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	cloudWatchMutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
)

func newCloudWatchAlarmBrowserModel(alarms []cloudWatchAlarmInfo) cloudWatchAlarmBrowserModel {
	return cloudWatchAlarmBrowserModel{alarms: alarms}
}

func (m cloudWatchAlarmBrowserModel) Init() tea.Cmd { return nil }

func (m cloudWatchAlarmBrowserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case tea.KeyMsg:
		if m.details {
			switch msg.String() {
			case "esc", "backspace", "left":
				m.details = false
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		switch msg.String() {
		case "up", "k":
			if m.selected > 0 {
				m.selected--
			}
		case "down", "j":
			if m.selected < len(m.alarms)-1 {
				m.selected++
			}
		case "enter":
			if len(m.alarms) > 0 {
				m.details = true
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m cloudWatchAlarmBrowserModel) View() string {
	if m.details {
		return m.detailsView()
	}
	var b strings.Builder
	b.WriteString(cloudWatchTitleStyle.Render("CLOUDWATCH METRIC ALARMS"))
	b.WriteString("\n")
	b.WriteString(cloudWatchMutedStyle.Render("↑/↓ Navigate   Enter Details   q Quit"))
	b.WriteString("\n\n")
	if len(m.alarms) == 0 {
		b.WriteString("No CloudWatch metric alarms found.\n")
		return b.String()
	}
	visibleRows := m.height - 6
	if visibleRows < 1 {
		visibleRows = len(m.alarms)
	}
	start := 0
	if m.selected >= visibleRows {
		start = m.selected - visibleRows + 1
	}
	end := start + visibleRows
	if end > len(m.alarms) {
		end = len(m.alarms)
	}
	for i := start; i < end; i++ {
		alarm := m.alarms[i]
		line := fmt.Sprintf("%-34s  %-18s  %-20s  %s", alarm.Name, alarm.State, alarm.Namespace, alarm.MetricName)
		if i == m.selected {
			b.WriteString(cloudWatchSelectedStyle.Render("› " + line))
		} else {
			b.WriteString("  " + line)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (m cloudWatchAlarmBrowserModel) detailsView() string {
	alarm := m.alarms[m.selected]
	var b strings.Builder
	b.WriteString(cloudWatchTitleStyle.Render("CLOUDWATCH ALARM DETAILS"))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "Name:                 %s\n", displayEC2Value(alarm.Name))
	fmt.Fprintf(&b, "ARN:                  %s\n", displayEC2Value(alarm.ARN))
	fmt.Fprintf(&b, "State:                %s\n", displayEC2Value(alarm.State))
	fmt.Fprintf(&b, "State reason:         %s\n", displayEC2Value(alarm.StateReason))
	fmt.Fprintf(&b, "Description:          %s\n", displayEC2Value(alarm.Description))
	fmt.Fprintf(&b, "Namespace:            %s\n", displayEC2Value(alarm.Namespace))
	fmt.Fprintf(&b, "Metric:               %s\n", displayEC2Value(alarm.MetricName))
	fmt.Fprintf(&b, "Dimensions:           %s\n", cloudWatchAlarmDimensions(alarm.Dimensions))
	fmt.Fprintf(&b, "Statistic:            %s\n", displayEC2Value(alarm.Statistic))
	fmt.Fprintf(&b, "Period:               %d seconds\n", alarm.PeriodSeconds)
	fmt.Fprintf(&b, "Evaluation periods:   %d\n", alarm.EvaluationPeriods)
	fmt.Fprintf(&b, "Comparison:           %s\n", displayEC2Value(alarm.ComparisonOperator))
	fmt.Fprintf(&b, "Threshold:            %s\n", formatAlarmThreshold(alarm.Threshold))
	fmt.Fprintf(&b, "Treat missing data:   %s\n", displayEC2Value(alarm.TreatMissingData))
	fmt.Fprintf(&b, "Actions enabled:      %s\n", yesNo(alarm.ActionsEnabled))
	fmt.Fprintf(&b, "Alarm actions:        %s\n", strings.Join(alarm.AlarmActions, ", "))
	fmt.Fprintf(&b, "OK actions:           %s\n", strings.Join(alarm.OKActions, ", "))
	b.WriteString("\n" + cloudWatchMutedStyle.Render("Esc / Backspace Return to alarms   q Quit"))
	return b.String()
}
