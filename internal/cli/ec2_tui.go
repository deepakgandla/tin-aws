package cli

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ec2BrowserModel struct {
	instances []ec2InstanceInfo
	selected int
	showDetails bool
	height int
}

var (
	ec2SelectedStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#2563EB")).
		Bold(true).
		Padding(0, 1)
	ec2TitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	ec2MutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	ec2RunningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E")).Bold(true)
	ec2StoppedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")).Bold(true)
)

func newEC2BrowserModel(instances []ec2InstanceInfo) ec2BrowserModel {
	return ec2BrowserModel{instances: instances}
}

func (m ec2BrowserModel) Init() tea.Cmd { return nil }

func (m ec2BrowserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case tea.KeyMsg:
		if m.showDetails {
			switch msg.String() {
			case "esc", "backspace", "left":
				m.showDetails = false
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
			if m.selected < len(m.instances)-1 {
				m.selected++
			}
		case "enter":
			if len(m.instances) > 0 {
				m.showDetails = true
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m ec2BrowserModel) View() string {
	if m.showDetails {
		return m.detailsView()
	}
	var b strings.Builder
	b.WriteString(ec2TitleStyle.Render("EC2 INSTANCES"))
	b.WriteString("\n")
	b.WriteString(ec2MutedStyle.Render("↑/↓ Navigate   Enter Open details   q Quit"))
	b.WriteString("\n\n")
	if len(m.instances) == 0 {
		b.WriteString("No EC2 instances found.\n")
		return b.String()
	}

	visibleRows := m.height - 6
	if visibleRows < 1 {
		visibleRows = len(m.instances)
	}
	start := 0
	if m.selected >= visibleRows {
		start = m.selected - visibleRows + 1
	}
	end := start + visibleRows
	if end > len(m.instances) {
		end = len(m.instances)
	}
	for i := start; i < end; i++ {
		instance := m.instances[i]
		name := instance.Name
		if name == "" {
			name = "-"
		}
		line := fmt.Sprintf("%-20s  %-28s  %-12s  %-14s  %s",
			instance.InstanceID, name, instance.State, instance.InstanceType, instance.AvailabilityZone)
		if i == m.selected {
			b.WriteString(ec2SelectedStyle.Render("› " + line))
		} else {
			b.WriteString("  " + line)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (m ec2BrowserModel) detailsView() string {
	instance := m.instances[m.selected]
	var b strings.Builder
	b.WriteString(ec2TitleStyle.Render("EC2 INSTANCE DETAILS"))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "Name:                  %s\n", displayEC2Value(instance.Name))
	fmt.Fprintf(&b, "Instance ID:           %s\n", displayEC2Value(instance.InstanceID))
	state := instance.State
	if state == "running" {
		state = ec2RunningStyle.Render(state)
	} else if state == "stopped" {
		state = ec2StoppedStyle.Render(state)
	}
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
	if len(instance.SecurityGroups) > 0 {
		securityGroups = strings.Join(instance.SecurityGroups, ", ")
	}
	fmt.Fprintf(&b, "Security groups:       %s\n", securityGroups)
	b.WriteString("\n")
	b.WriteString(ec2MutedStyle.Render("Esc / Backspace Return to instances   q Quit"))
	return b.String()
}

func displayEC2Value(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}
	return value
}

func instanceRegionFromAZ(availabilityZone string) string {
	if len(availabilityZone) > 1 {
		return availabilityZone[:len(availabilityZone)-1]
	}
	return "-"
}
