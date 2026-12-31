package cli

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type topologySection int

const (
	topologyOverview topologySection = iota
	topologyNetwork
	topologySecurity
	topologyStorage
)

type topologyNode struct {
	Kind string
	Name string
	Summary string
	Details []string
	Warning bool
}

type topologyRefreshMsg struct {
	topology ec2Topology
	err error
}

type ec2TopologyModel struct {
	ctx context.Context
	client ec2TopologyAPI
	instanceID string
	topology ec2Topology
	section topologySection
	selected int
	showDetails bool
	searching bool
	search string
	busy bool
	status string
}

var (
	topologyHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	topologySelectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Background(lipgloss.Color("#2563EB")).Padding(0, 1)
	topologyGoodStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#22C55E"))
	topologyWarnStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F59E0B")).Bold(true)
	topologyDimStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
	topologyPanelStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
)

func newEC2TopologyModel(ctx context.Context, client ec2TopologyAPI, id string, topology ec2Topology) ec2TopologyModel {
	return ec2TopologyModel{ctx: ctx, client: client, instanceID: id, topology: topology}
}

func (m ec2TopologyModel) Init() tea.Cmd { return nil }

func (m ec2TopologyModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case topologyRefreshMsg:
		m.busy = false
		if msg.err != nil {
			m.status = "Refresh failed: " + msg.err.Error()
		} else {
			m.topology = msg.topology
			m.selected = 0
			m.status = "Topology refreshed from AWS."
		}
	case tea.KeyMsg:
		if m.busy { return m, nil }
		if m.searching {
			switch msg.String() {
			case "esc":
				m.searching = false
				m.search = ""
			case "enter":
				m.searching = false
				m.selected = 0
			case "backspace":
				if len(m.search) > 0 { m.search = m.search[:len(m.search)-1] }
			default:
				if len(msg.String()) == 1 { m.search += msg.String() }
			}
			return m, nil
		}
		if m.showDetails {
			switch msg.String() {
			case "esc", "backspace", "left", "enter":
				m.showDetails = false
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "tab", "right":
			m.section = (m.section + 1) % 4
			m.selected = 0
		case "shift+tab", "left":
			m.section = (m.section + 3) % 4
			m.selected = 0
		case "up", "k":
			if m.selected > 0 { m.selected-- }
		case "down", "j":
			nodes := m.visibleNodes()
			if m.selected < len(nodes)-1 { m.selected++ }
		case "enter":
			if len(m.visibleNodes()) > 0 { m.showDetails = true }
		case "/":
			m.searching = true
			m.search = ""
		case "r":
			m.busy = true
			return m, m.refresh()
		case "t":
			m.section = topologyNetwork
			m.selected = 0
			m.status = "Network view shows configured route targets and attached controls; it is not an active packet probe."
		}
	}
	return m, nil
}

func (m ec2TopologyModel) refresh() tea.Cmd {
	ctx, client, id := m.ctx, m.client, m.instanceID
	return func() tea.Msg {
		topology, err := buildEC2Topology(ctx, client, id)
		return topologyRefreshMsg{topology: topology, err: err}
	}
}

func (m ec2TopologyModel) View() string {
	if m.showDetails { return m.detailsView() }
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", topologyHeaderStyle.Render("EC2 TOPOLOGY EXPLORER"), m.topology.Instance.InstanceID)
	fmt.Fprintf(&b, "%s\n", topologyDimStyle.Render("←/→ or Tab: views   ↑/↓: select   Enter: details   /: search   t: network trace   r: refresh   q: quit"))
	b.WriteString(m.tabsView())
	if m.searching {
		fmt.Fprintf(&b, "\nSearch: %s█\n", m.search)
	} else if m.search != "" {
		fmt.Fprintf(&b, "\nFilter: %s  (press / to edit)\n", m.search)
	}
	b.WriteString("\n")
	nodes := m.visibleNodes()
	if len(nodes) == 0 {
		b.WriteString(topologyDimStyle.Render("No matching resources in this view."))
	} else {
		for index, node := range nodes {
			icon := "●"
			if node.Warning { icon = topologyWarnStyle.Render("!") } else { icon = topologyGoodStyle.Render(icon) }
			line := fmt.Sprintf("%s %-18s %-26s %s", icon, node.Kind, node.Name, node.Summary)
			if index == m.selected { b.WriteString(topologySelectedStyle.Render("› "+line)) } else { b.WriteString("  "+line) }
			b.WriteString("\n")
		}
	}
	if m.busy { b.WriteString("\nRefreshing topology...\n") }
	if m.status != "" { b.WriteString("\n"+topologyDimStyle.Render(m.status)+"\n") }
	return b.String()
}

func (m ec2TopologyModel) tabsView() string {
	names := []string{"Overview", "Network", "Security", "Storage"}
	var parts []string
	for index, name := range names {
		if topologySection(index) == m.section { parts = append(parts, topologySelectedStyle.Render(name)) } else { parts = append(parts, topologyDimStyle.Render(name)) }
	}
	return strings.Join(parts, "  ")
}

func (m ec2TopologyModel) allNodes() []topologyNode {
	i := m.topology.Instance
	nodes := []topologyNode{{Kind:"EC2", Name:i.InstanceID, Summary:fmt.Sprintf("%s · %s · %s", i.Name, i.State, i.InstanceType), Details:[]string{"Name: "+displayEC2Value(i.Name), "State: "+i.State, "Type: "+i.InstanceType, "VPC: "+i.VPCID}}}
	for _, n := range m.topology.Network {
		nodes = append(nodes, topologyNode{Kind:"SUBNET", Name:n.SubnetID, Summary:n.SubnetCIDR, Details:[]string{"VPC: "+n.VPCID, "CIDR: "+n.SubnetCIDR, fmt.Sprintf("Map public IP on launch: %t", n.AutoAssignPublicIP)}})
		nodes = append(nodes, topologyNode{Kind:"ROUTE TABLE", Name:n.RouteTableID, Summary:fmt.Sprintf("%d routes",len(n.Routes)), Details:topologyRouteDetails(n.Routes)})
		nodes = append(nodes, topologyNode{Kind:"NETWORK ACL", Name:n.NetworkACLID, Summary:fmt.Sprintf("%d rules",len(n.ACLRules)), Details:topologyACLDetails(n.ACLRules)})
		nodes = append(nodes, topologyNode{Kind:"ENI", Name:n.ENIID, Summary:fmt.Sprintf("private %s · public %s",displayEC2Value(n.PrivateIP),displayEC2Value(n.PublicIP)), Details:[]string{"Private IP: "+n.PrivateIP,"Public IP: "+n.PublicIP}})
		for _, g := range n.SecurityGroups {
			warning := false
			for _, rule := range g.Inbound { for _, source := range rule.Sources { if source=="0.0.0.0/0" || source=="::/0" { warning=true } } }
			nodes = append(nodes, topologyNode{Kind:"SECURITY GROUP",Name:g.Name+" ("+g.ID+")",Summary:fmt.Sprintf("%d inbound · %d outbound",len(g.Inbound),len(g.Outbound)),Warning:warning,Details:topologySGDetails(g)})
		}
	}
	for _, v := range m.topology.Volumes {
		nodes = append(nodes, topologyNode{Kind:"EBS",Name:v.VolumeID,Summary:fmt.Sprintf("%s · %d GiB · %s",v.Device,v.SizeGiB,v.Type),Details:[]string{"Device: "+v.Device,fmt.Sprintf("Size: %d GiB",v.SizeGiB),"Type: "+v.Type,fmt.Sprintf("Encrypted: %t",v.Encrypted),"State: "+v.State}})
	}
	for _, finding := range m.topology.Findings {
		warning := !strings.HasPrefix(finding,"No basic")
		nodes = append(nodes, topologyNode{Kind:"FINDING",Name:"Configuration check",Summary:finding,Warning:warning,Details:[]string{finding}})
	}
	return nodes
}

func (m ec2TopologyModel) visibleNodes() []topologyNode {
	all := m.allNodes()
	filtered := make([]topologyNode,0,len(all))
	for _, node := range all {
		include := false
		switch m.section {
		case topologyOverview:
			include = node.Kind=="EC2" || node.Kind=="SUBNET" || node.Kind=="ENI" || node.Kind=="EBS" || node.Kind=="FINDING"
		case topologyNetwork:
			include = node.Kind=="SUBNET" || node.Kind=="ROUTE TABLE" || node.Kind=="NETWORK ACL" || node.Kind=="ENI"
		case topologySecurity:
			include = node.Kind=="SECURITY GROUP" || node.Kind=="NETWORK ACL" || node.Kind=="FINDING"
		case topologyStorage:
			include = node.Kind=="EBS"
		}
		if include && (m.search=="" || strings.Contains(strings.ToLower(node.Kind+" "+node.Name+" "+node.Summary),strings.ToLower(m.search))) {
			filtered=append(filtered,node)
		}
	}
	return filtered
}

func (m ec2TopologyModel) detailsView() string {
	nodes:=m.visibleNodes()
	if m.selected>=len(nodes) { return "No resource selected." }
	node:=nodes[m.selected]
	var b strings.Builder
	fmt.Fprintf(&b,"%s  %s\n\n",topologyHeaderStyle.Render(node.Kind),node.Name)
	for _, detail:=range node.Details { fmt.Fprintf(&b,"  %s\n",detail) }
	fmt.Fprintf(&b,"\n%s\n",topologyDimStyle.Render("Enter / Esc: back   q: quit"))
	return topologyPanelStyle.Render(b.String())
}

func topologyRouteDetails(routes []ec2TopologyRoute) []string {
	lines:=[]string{}
	for _,r:=range routes { lines=append(lines,fmt.Sprintf("%s → %s (%s)",r.Destination,r.Target,r.State)) }
	if len(lines)==0 { lines=append(lines,"No routes returned") }
	return lines
}
func topologyACLDetails(rules []ec2TopologyACLRule) []string {
	lines:=[]string{}
	for _,r:=range rules { direction:="IN";if r.Egress{direction="OUT"};lines=append(lines,fmt.Sprintf("#%d %s %s %s %s ports=%s",r.Number,direction,r.RuleAction,r.Protocol,r.CIDR,displayEC2Value(r.PortRange))) }
	if len(lines)==0 { lines=append(lines,"No ACL rules returned") }
	return lines
}
func topologySGDetails(g ec2TopologySecurityGroup) []string {
	lines:=[]string{"ID: "+g.ID,"Inbound:"}
	for _,r:=range g.Inbound { lines=append(lines,"  "+formatTopologySGRule(r)) }
	lines=append(lines,"Outbound:")
	for _,r:=range g.Outbound { lines=append(lines,"  "+formatTopologySGRule(r)) }
	return lines
}
