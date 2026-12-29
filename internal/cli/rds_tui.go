package cli

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type rdsBrowserModel struct {
	instances []rdsInstanceInfo
	selected  int
	details   bool
	height    int
}

var (
	rdsSelectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#2563EB")).Bold(true).Padding(0, 1)
	rdsTitleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	rdsMutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
)

func newRDSBrowserModel(instances []rdsInstanceInfo) rdsBrowserModel {
	return rdsBrowserModel{instances: instances}
}

func (m rdsBrowserModel) Init() tea.Cmd { return nil }

func (m rdsBrowserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
			if m.selected < len(m.instances)-1 {
				m.selected++
			}
		case "enter":
			if len(m.instances) > 0 {
				m.details = true
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m rdsBrowserModel) View() string {
	if m.details {
		return m.detailsView()
	}
	var b strings.Builder
	b.WriteString(rdsTitleStyle.Render("RDS DB INSTANCES"))
	b.WriteString("\n")
	b.WriteString(rdsMutedStyle.Render("↑/↓ Navigate   Enter Details   q Quit"))
	b.WriteString("\n\n")
	if len(m.instances) == 0 {
		b.WriteString("No RDS DB instances found.\n")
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
		db := m.instances[i]
		line := fmt.Sprintf("%-28s  %-16s  %-12s  %-12s  %s", db.Identifier, db.Status, db.Engine, db.EngineVersion, db.InstanceClass)
		if i == m.selected {
			b.WriteString(rdsSelectedStyle.Render("› " + line))
		} else {
			b.WriteString("  " + line)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func (m rdsBrowserModel) detailsView() string {
	db := m.instances[m.selected]
	var b strings.Builder
	b.WriteString(rdsTitleStyle.Render("RDS DB INSTANCE DETAILS"))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "Identifier:           %s\n", displayEC2Value(db.Identifier))
	fmt.Fprintf(&b, "Status:               %s\n", displayEC2Value(db.Status))
	fmt.Fprintf(&b, "Engine:               %s\n", displayEC2Value(db.Engine))
	fmt.Fprintf(&b, "Engine version:       %s\n", displayEC2Value(db.EngineVersion))
	fmt.Fprintf(&b, "Instance class:       %s\n", displayEC2Value(db.InstanceClass))
	fmt.Fprintf(&b, "Endpoint:             %s\n", displayEC2Value(db.Endpoint))
	fmt.Fprintf(&b, "Port:                 %d\n", db.Port)
	fmt.Fprintf(&b, "Allocated storage:    %d GiB\n", db.AllocatedStorage)
	fmt.Fprintf(&b, "Storage type:         %s\n", displayEC2Value(db.StorageType))
	fmt.Fprintf(&b, "Multi-AZ:             %s\n", yesNo(db.MultiAZ))
	fmt.Fprintf(&b, "Storage encrypted:    %s\n", yesNo(db.Encrypted))
	fmt.Fprintf(&b, "Publicly accessible:  %s\n", yesNo(db.PubliclyAccessible))
	fmt.Fprintf(&b, "VPC ID:               %s\n", displayEC2Value(db.VPCID))
	fmt.Fprintf(&b, "Security groups:      %s\n", strings.Join(db.SecurityGroups, ", "))
	fmt.Fprintf(&b, "Parameter groups:     %s\n", strings.Join(db.ParameterGroups, ", "))
	fmt.Fprintf(&b, "Created:              %s\n", formatRDSDate(db.CreatedAt))
	b.WriteString("\n" + rdsMutedStyle.Render("Esc / Backspace Return to instances   q Quit"))
	return b.String()
}

func formatRDSDate(value *time.Time) string {
	if value == nil {
		return "unknown"
	}
	return value.Format(time.RFC3339)
}
