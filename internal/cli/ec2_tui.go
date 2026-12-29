package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ec2Action string

const (
	ec2ActionStart ec2Action = "start"
	ec2ActionStop ec2Action = "stop"
	ec2ActionReboot ec2Action = "reboot"
	ec2ActionTerminate ec2Action = "terminate"
)

type ec2BrowserModel struct {
	ctx context.Context
	client ec2ControlAPI
	instances []ec2InstanceInfo
	selected int
	showDetails bool
	showActions bool
	confirming bool
	confirmingTerminate bool
	actionIndex int
	pendingAction ec2Action
	busy bool
	status string
	height int
}

type ec2OperationMsg struct {
	instances []ec2InstanceInfo
	instanceID string
	action ec2Action
	err error
}

var (
	ec2SelectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#2563EB")).Bold(true).Padding(0, 1)
	ec2TitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	ec2MutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	ec2RunningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E")).Bold(true)
	ec2StoppedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")).Bold(true)
	ec2DangerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#EF4444")).Bold(true)
)

func newEC2BrowserModel(ctx context.Context, instances []ec2InstanceInfo, client ec2ControlAPI) ec2BrowserModel {
	return ec2BrowserModel{ctx: ctx, instances: instances, client: client}
}

func (m ec2BrowserModel) Init() tea.Cmd { return nil }

func (m ec2BrowserModel) actionsForSelected() []ec2Action {
	if len(m.instances) == 0 || m.selected >= len(m.instances) { return nil }
	switch m.instances[m.selected].State {
	case "running":
		return []ec2Action{ec2ActionStop, ec2ActionReboot, ec2ActionTerminate}
	case "stopped":
		return []ec2Action{ec2ActionStart, ec2ActionTerminate}
	default:
		return nil
	}
}

func (m ec2BrowserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case ec2OperationMsg:
		m.busy = false
		if msg.err != nil {
			m.status = fmt.Sprintf("%s request failed: %v", msg.action, msg.err)
		} else {
			m.instances = msg.instances
			m.selected = findEC2Instance(m.instances, msg.instanceID)
			m.status = fmt.Sprintf("%s request accepted; instance inventory refreshed", msg.action)
		}
		m.showActions, m.confirming, m.confirmingTerminate = false, false, false
	case tea.KeyMsg:
		if m.busy { return m, nil }
		if m.confirmingTerminate {
			switch msg.String() {
			case "t":
				m.busy = true
				return m, m.runAction(m.pendingAction)
			case "esc", "n", "q":
				m.confirmingTerminate = false
				m.confirming = false
			}
			return m, nil
		}
		if m.confirming {
			switch msg.String() {
			case "y":
				if m.pendingAction == ec2ActionTerminate {
					m.confirmingTerminate = true
				} else {
					m.busy = true
					return m, m.runAction(m.pendingAction)
				}
			case "n", "esc":
				m.confirming = false
			}
			return m, nil
		}
		if m.showActions {
			actions := m.actionsForSelected()
			switch msg.String() {
			case "up", "k":
				if m.actionIndex > 0 { m.actionIndex-- }
			case "down", "j":
				if m.actionIndex < len(actions)-1 { m.actionIndex++ }
			case "enter":
				if len(actions) > 0 {
					m.pendingAction = actions[m.actionIndex]
					m.confirming = true
				}
			case "esc", "backspace":
				m.showActions = false
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		if m.showDetails {
			switch msg.String() {
			case "a":
				m.openActions()
			case "esc", "backspace", "left":
				m.showDetails = false
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		switch msg.String() {
		case "up", "k":
			if m.selected > 0 { m.selected-- }
		case "down", "j":
			if m.selected < len(m.instances)-1 { m.selected++ }
		case "enter":
			if len(m.instances) > 0 { m.showDetails = true }
		case "a":
			m.openActions()
		case "r":
			m.busy = true
			return m, m.refresh()
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *ec2BrowserModel) openActions() {
	if len(m.actionsForSelected()) > 0 {
		m.showActions = true
		m.actionIndex = 0
	} else {
		m.status = "No actions are available for this instance state."
	}
}

func (m ec2BrowserModel) selectedID() string {
	if len(m.instances) == 0 || m.selected >= len(m.instances) { return "" }
	return m.instances[m.selected].InstanceID
}

func findEC2Instance(instances []ec2InstanceInfo, id string) int {
	for i, instance := range instances { if instance.InstanceID == id { return i } }
	if len(instances) == 0 { return 0 }
	return 0
}

func (m ec2BrowserModel) refresh() tea.Cmd {
	return func() tea.Msg {
		instances, err := listEC2Instances(m.ctx, m.client)
		return ec2OperationMsg{instances: instances, instanceID: m.selectedID(), err: err, action: "refresh"}
	}
}

func (m ec2BrowserModel) runAction(action ec2Action) tea.Cmd {
	id := m.selectedID()
	return func() tea.Msg {
		var err error
		ids := []string{id}
		switch action {
		case ec2ActionStart:
			_, err = m.client.StartInstances(m.ctx, &ec2.StartInstancesInput{InstanceIds: ids})
		case ec2ActionStop:
			_, err = m.client.StopInstances(m.ctx, &ec2.StopInstancesInput{InstanceIds: ids})
		case ec2ActionReboot:
			_, err = m.client.RebootInstances(m.ctx, &ec2.RebootInstancesInput{InstanceIds: ids})
		case ec2ActionTerminate:
			_, err = m.client.TerminateInstances(m.ctx, &ec2.TerminateInstancesInput{InstanceIds: ids})
		}
		if err != nil { return ec2OperationMsg{instanceID: id, action: action, err: err} }
		instances, refreshErr := listEC2Instances(m.ctx, m.client)
		return ec2OperationMsg{instances: instances, instanceID: id, action: action, err: refreshErr}
	}
}

func (m ec2BrowserModel) View() string {
	if m.confirmingTerminate { return m.terminateConfirmationView() }
	if m.confirming { return m.confirmationView() }
	if m.showActions { return m.actionsView() }
	if m.showDetails { return m.detailsView() }
	var b strings.Builder
	b.WriteString(ec2TitleStyle.Render("EC2 INSTANCES"))
	b.WriteString("\n")
	b.WriteString(ec2MutedStyle.Render("↑/↓ Navigate   Enter Details   a Actions   r Refresh   q Quit"))
	b.WriteString("\n\n")
	if len(m.instances) == 0 { b.WriteString("No EC2 instances found.\n") }
	for i, instance := range m.instances {
		name := instance.Name
		if name == "" { name = "-" }
		line := fmt.Sprintf("%-20s  %-28s  %-12s  %-14s  %s", instance.InstanceID, name, instance.State, instance.InstanceType, instance.AvailabilityZone)
		if i == m.selected { b.WriteString(ec2SelectedStyle.Render("› "+line)) } else { b.WriteString("  "+line) }
		b.WriteString("\n")
	}
	if m.busy { b.WriteString("\nWorking...\n") }
	if m.status != "" { b.WriteString("\n"+m.status+"\n") }
	return b.String()
}

func (m ec2BrowserModel) actionsView() string {
	actions := m.actionsForSelected()
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n\nInstance: %s (%s)\nCurrent state: %s\n\n", ec2TitleStyle.Render("INSTANCE ACTIONS"), m.instances[m.selected].InstanceID, displayEC2Value(m.instances[m.selected].Name), m.instances[m.selected].State)
	for i, action := range actions {
		line := string(action)
		if action == ec2ActionTerminate { line = ec2DangerStyle.Render(line) }
		if i == m.actionIndex { b.WriteString(ec2SelectedStyle.Render("› "+line)) } else { b.WriteString("  "+line) }
		b.WriteString("\n")
	}
	b.WriteString("\n"+ec2MutedStyle.Render("↑/↓ Select   Enter Continue   Esc Cancel"))
	return b.String()
}

func (m ec2BrowserModel) confirmationView() string {
	return fmt.Sprintf("%s\n\n%s instance %s?\n\n%s", ec2TitleStyle.Render("CONFIRM EC2 ACTION"), strings.ToUpper(string(m.pendingAction)), m.selectedID(), ec2MutedStyle.Render("Press y to continue or n / Esc to cancel."))
}

func (m ec2BrowserModel) terminateConfirmationView() string {
	return fmt.Sprintf("%s\n\n%s\n\n%s", ec2TitleStyle.Render("FINAL TERMINATION CONFIRMATION"), ec2DangerStyle.Render("This permanently terminates instance "+m.selectedID()+". This cannot be undone."), ec2MutedStyle.Render("Press t to confirm termination, or Esc to cancel."))
}

func (m ec2BrowserModel) detailsView() string {
	instance := m.instances[m.selected]
	var b strings.Builder
	b.WriteString(ec2TitleStyle.Render("EC2 INSTANCE DETAILS"))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "Name:                  %s\n", displayEC2Value(instance.Name))
	fmt.Fprintf(&b, "Instance ID:           %s\n", displayEC2Value(instance.InstanceID))
	state := instance.State
	if state == "running" { state = ec2RunningStyle.Render(state) } else if state == "stopped" { state = ec2StoppedStyle.Render(state) }
	fmt.Fprintf(&b, "State:                 %s\n", displayEC2Value(state))
	fmt.Fprintf(&b, "Instance type:         %s\n", displayEC2Value(instance.InstanceType))
	fmt.Fprintf(&b, "Availability Zone:     %s\n", displayEC2Value(instance.AvailabilityZone))
	fmt.Fprintf(&b, "Region:                %s\n", displayEC2Value(instanceRegionFromAZ(instance.AvailabilityZone)))
	fmt.Fprintf(&b, "Private IP:            %s\n", displayEC2Value(instance.PrivateIP))
	fmt.Fprintf(&b, "Public IP:             %s\n", displayEC2Value(instance.PublicIP))
	fmt.Fprintf(&b, "Launch time:           %s\n", formatS3Date(instance.LaunchTime))
	fmt.Fprintf(&b, "VPC ID:                %s\n", displayEC2Value(instance.VPCID))
	fmt.Fprintf(&b, "Subnet ID:             %s\n", displayEC2Value(instance.SubnetID))
	fmt.Fprintf(&b, "Key pair:              %s\n", displayEC2Value(instance.KeyName))
	fmt.Fprintf(&b, "Platform:              %s\n", displayEC2Value(instance.PlatformDetails))
	fmt.Fprintf(&b, "Architecture:          %s\n", displayEC2Value(instance.Architecture))
	fmt.Fprintf(&b, "Root device:           %s\n", displayEC2Value(instance.RootDeviceName))
	fmt.Fprintf(&b, "IAM instance profile:  %s\n", displayEC2Value(instance.IAMInstanceProfile))
	securityGroups := "-"
	if len(instance.SecurityGroups) > 0 { securityGroups = strings.Join(instance.SecurityGroups, ", ") }
	fmt.Fprintf(&b, "Security groups:       %s\n", securityGroups)
	b.WriteString("\n"+ec2MutedStyle.Render("a Actions   Esc / Backspace Return   q Quit"))
	return b.String()
}

func displayEC2Value(value string) string {
	if strings.TrimSpace(value) == "" { return "-" }
	return value
}

func instanceRegionFromAZ(availabilityZone string) string {
	if len(availabilityZone) > 1 { return availabilityZone[:len(availabilityZone)-1] }
	return "-"
}
