package cli

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
)

type ec2TopologyAPI interface {
	DescribeInstances(context.Context, *ec2.DescribeInstancesInput, ...func(*ec2.Options)) (*ec2.DescribeInstancesOutput, error)
	DescribeSubnets(context.Context, *ec2.DescribeSubnetsInput, ...func(*ec2.Options)) (*ec2.DescribeSubnetsOutput, error)
	DescribeRouteTables(context.Context, *ec2.DescribeRouteTablesInput, ...func(*ec2.Options)) (*ec2.DescribeRouteTablesOutput, error)
	DescribeNetworkAcls(context.Context, *ec2.DescribeNetworkAclsInput, ...func(*ec2.Options)) (*ec2.DescribeNetworkAclsOutput, error)
	DescribeSecurityGroups(context.Context, *ec2.DescribeSecurityGroupsInput, ...func(*ec2.Options)) (*ec2.DescribeSecurityGroupsOutput, error)
	DescribeVolumes(context.Context, *ec2.DescribeVolumesInput, ...func(*ec2.Options)) (*ec2.DescribeVolumesOutput, error)
}

type ec2Topology struct {
	Instance ec2InstanceInfo `json:"instance"`
	Network []ec2TopologyInterface `json:"network_interfaces"`
	Volumes []ec2TopologyVolume `json:"volumes"`
	Findings []string `json:"findings"`
}
type ec2TopologyInterface struct {
	ENIID string `json:"eni_id"`
	PrivateIP string `json:"private_ip,omitempty"`
	PublicIP string `json:"public_ip,omitempty"`
	SubnetID string `json:"subnet_id,omitempty"`
	VPCID string `json:"vpc_id,omitempty"`
	SubnetCIDR string `json:"subnet_cidr,omitempty"`
	AutoAssignPublicIP bool `json:"map_public_ip_on_launch"`
	RouteTableID string `json:"route_table_id,omitempty"`
	Routes []ec2TopologyRoute `json:"routes"`
	NetworkACLID string `json:"network_acl_id,omitempty"`
	ACLRules []ec2TopologyACLRule `json:"network_acl_rules"`
	SecurityGroups []ec2TopologySecurityGroup `json:"security_groups"`
}
type ec2TopologyRoute struct { Destination string `json:"destination"`; Target string `json:"target"`; State string `json:"state"` }
type ec2TopologyACLRule struct { Number int32 `json:"rule_number"`; Egress bool `json:"egress"`; Protocol string `json:"protocol"`; RuleAction string `json:"action"`; CIDR string `json:"cidr,omitempty"`; PortRange string `json:"port_range,omitempty"` }
type ec2TopologySecurityGroup struct { ID string `json:"group_id"`; Name string `json:"group_name"`; Inbound []ec2SecurityGroupRule `json:"inbound_rules"`; Outbound []ec2SecurityGroupRule `json:"outbound_rules"` }
type ec2TopologyVolume struct { VolumeID string `json:"volume_id"`; Device string `json:"device"`; SizeGiB int32 `json:"size_gib"`; Type string `json:"type"`; Encrypted bool `json:"encrypted"`; State string `json:"state"` }

func newEC2TopologyCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{
		Use: "topology INSTANCE_ID",
		Short: "Display an EC2 instance's network topology and attached resources",
		Long: "Displays a static, nested topology diagram of the VPC, subnet, route table, network ACL, network interfaces, security groups, EC2 instance and EBS volumes. Use --output json for automation.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil { return err }
			if cfg.Region == "" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
			result, err := buildEC2Topology(cmd.Context(), ec2.NewFromConfig(cfg), args[0])
			if err != nil { return apperr.Wrap("build EC2 topology", err) }
			return renderEC2Topology(cmd, settings.Output, result)
		},
	}
}

func buildEC2Topology(ctx context.Context,c ec2TopologyAPI,id string)(ec2Topology,error){
	out,err:=c.DescribeInstances(ctx,&ec2.DescribeInstancesInput{InstanceIds:[]string{id}})
	if err!=nil{return ec2Topology{},fmt.Errorf("describe instance: %w",err)}
	if len(out.Reservations)==0||len(out.Reservations[0].Instances)==0{return ec2Topology{},fmt.Errorf("instance %q was not returned by EC2",id)}
	inst:=out.Reservations[0].Instances[0]
	result:=ec2Topology{Instance:mapEC2Instance(inst),Network:[]ec2TopologyInterface{},Volumes:[]ec2TopologyVolume{},Findings:[]string{}}
	subnetIDs:=[]string{}; groupIDs:=[]string{}; volumeIDs:=[]string{}
	for _,eni:=range inst.NetworkInterfaces { if eni.SubnetId!=nil{subnetIDs=append(subnetIDs,*eni.SubnetId)}; for _,g:=range eni.Groups{if g.GroupId!=nil{groupIDs=append(groupIDs,*g.GroupId)}} }
	for _,m:=range inst.BlockDeviceMappings{if m.Ebs!=nil&&m.Ebs.VolumeId!=nil{volumeIDs=append(volumeIDs,*m.Ebs.VolumeId)}}
	subnets:=map[string]types.Subnet{}; if len(subnetIDs)>0 {p,e:=c.DescribeSubnets(ctx,&ec2.DescribeSubnetsInput{SubnetIds:subnetIDs});if e!=nil{return ec2Topology{},fmt.Errorf("describe subnets: %w",e)};for _,s:=range p.Subnets{subnets[aws.ToString(s.SubnetId)]=s}}
	routes:=map[string]types.RouteTable{}; if len(subnetIDs)>0 {p,e:=c.DescribeRouteTables(ctx,&ec2.DescribeRouteTablesInput{Filters:[]types.Filter{{Name:aws.String("association.subnet-id"),Values:subnetIDs}}});if e!=nil{return ec2Topology{},fmt.Errorf("describe route tables: %w",e)};for _,r:=range p.RouteTables{for _,a:=range r.Associations{if a.SubnetId!=nil{routes[*a.SubnetId]=r}}}}
	// A subnet without an explicit association uses the VPC's main route table.
	vpcIDs:=[]string{};for _,s:=range subnets{vpcIDs=append(vpcIDs,aws.ToString(s.VpcId))}
	if len(vpcIDs)>0 {p,e:=c.DescribeRouteTables(ctx,&ec2.DescribeRouteTablesInput{Filters:[]types.Filter{{Name:aws.String("vpc-id"),Values:vpcIDs}}});if e!=nil{return ec2Topology{},fmt.Errorf("describe VPC route tables: %w",e)};for _,r:=range p.RouteTables{for _,a:=range r.Associations{if aws.ToBool(a.Main)&&a.SubnetId==nil{for sid,s:=range subnets{if aws.ToString(s.VpcId)==aws.ToString(r.VpcId){if _,ok:=routes[sid];!ok{routes[sid]=r}}}}}}}
	acls:=map[string]types.NetworkAcl{};if len(subnetIDs)>0{p,e:=c.DescribeNetworkAcls(ctx,&ec2.DescribeNetworkAclsInput{Filters:[]types.Filter{{Name:aws.String("association.subnet-id"),Values:subnetIDs}}});if e!=nil{return ec2Topology{},fmt.Errorf("describe network ACLs: %w",e)};for _,a:=range p.NetworkAcls{for _,assoc:=range a.Associations{if assoc.SubnetId!=nil{acls[*assoc.SubnetId]=a}}}}
	groups:=map[string]types.SecurityGroup{};if len(groupIDs)>0{p,e:=c.DescribeSecurityGroups(ctx,&ec2.DescribeSecurityGroupsInput{GroupIds:groupIDs});if e!=nil{return ec2Topology{},fmt.Errorf("describe security groups: %w",e)};for _,g:=range p.SecurityGroups{groups[aws.ToString(g.GroupId)]=g}}
	for _,eni:=range inst.NetworkInterfaces {
		item:=ec2TopologyInterface{ENIID:aws.ToString(eni.NetworkInterfaceId),PrivateIP:aws.ToString(eni.PrivateIpAddress),SubnetID:aws.ToString(eni.SubnetId),VPCID:aws.ToString(eni.VpcId),Routes:[]ec2TopologyRoute{},ACLRules:[]ec2TopologyACLRule{},SecurityGroups:[]ec2TopologySecurityGroup{}}
		if eni.Association!=nil{item.PublicIP=aws.ToString(eni.Association.PublicIp)}
		if s,ok:=subnets[item.SubnetID];ok{item.SubnetCIDR=aws.ToString(s.CidrBlock);item.AutoAssignPublicIP=aws.ToBool(s.MapPublicIpOnLaunch)}
		if rt,ok:=routes[item.SubnetID];ok{item.RouteTableID=aws.ToString(rt.RouteTableId);for _,r:=range rt.Routes{dest:=aws.ToString(r.DestinationCidrBlock);if dest==""{dest=aws.ToString(r.DestinationIpv6CidrBlock)};target:=firstRouteTarget(r);state:=string(r.State);item.Routes=append(item.Routes,ec2TopologyRoute{Destination:dest,Target:target,State:state});if dest=="0.0.0.0/0"||dest=="::/0"{if strings.HasPrefix(target,"igw-")&&item.PublicIP==""{result.Findings=append(result.Findings,"Default route to an internet gateway exists, but this ENI has no public IPv4 address.")}}}}
		if acl,ok:=acls[item.SubnetID];ok{item.NetworkACLID=aws.ToString(acl.NetworkAclId);for _,r:=range acl.Entries{port:="";if r.PortRange!=nil{port=fmt.Sprintf("%d-%d",aws.ToInt32(r.PortRange.From),aws.ToInt32(r.PortRange.To))};cidr:=aws.ToString(r.CidrBlock);if cidr==""{cidr=aws.ToString(r.Ipv6CidrBlock)};item.ACLRules=append(item.ACLRules,ec2TopologyACLRule{Number:aws.ToInt32(r.RuleNumber),Egress:aws.ToBool(r.Egress),Protocol:aws.ToString(r.Protocol),RuleAction:string(r.RuleAction),CIDR:cidr,PortRange:port})}}
		for _,ref:=range eni.Groups{if g,ok:=groups[aws.ToString(ref.GroupId)];ok{item.SecurityGroups=append(item.SecurityGroups,ec2TopologySecurityGroup{ID:aws.ToString(g.GroupId),Name:aws.ToString(g.GroupName),Inbound:mapEC2SecurityGroupRules(g.IpPermissions),Outbound:mapEC2SecurityGroupRules(g.IpPermissionsEgress)});for _,rule:=range g.IpPermissions{for _,cidr:=range rule.IpRanges{if aws.ToString(cidr.CidrIp)=="0.0.0.0/0"{result.Findings=append(result.Findings,fmt.Sprintf("Security group %s has an inbound IPv4 rule open to 0.0.0.0/0.",aws.ToString(g.GroupId)))}};for _,cidr:=range rule.Ipv6Ranges{if aws.ToString(cidr.CidrIpv6)=="::/0"{result.Findings=append(result.Findings,fmt.Sprintf("Security group %s has an inbound IPv6 rule open to ::/0.",aws.ToString(g.GroupId)))}}}}}
		result.Network=append(result.Network,item)
	}
	if len(volumeIDs)>0{p,e:=c.DescribeVolumes(ctx,&ec2.DescribeVolumesInput{VolumeIds:volumeIDs});if e!=nil{return ec2Topology{},fmt.Errorf("describe attached volumes: %w",e)};byID:=map[string]types.Volume{};for _,v:=range p.Volumes{byID[aws.ToString(v.VolumeId)]=v};for _,m:=range inst.BlockDeviceMappings{if m.Ebs==nil{continue};if v,ok:=byID[aws.ToString(m.Ebs.VolumeId)];ok{result.Volumes=append(result.Volumes,ec2TopologyVolume{VolumeID:aws.ToString(v.VolumeId),Device:aws.ToString(m.DeviceName),SizeGiB:aws.ToInt32(v.Size),Type:string(v.VolumeType),Encrypted:aws.ToBool(v.Encrypted),State:string(v.State)})}}}
	if len(result.Findings)==0{result.Findings=append(result.Findings,"No basic public-ingress or default-route concern was detected by the checks in this report. This is not a full reachability analysis.")}
	return result,nil
}
func firstRouteTarget(r types.Route)string{for _,v:=range []string{aws.ToString(r.GatewayId),aws.ToString(r.NatGatewayId),aws.ToString(r.TransitGatewayId),aws.ToString(r.VpcPeeringConnectionId),aws.ToString(r.NetworkInterfaceId),aws.ToString(r.InstanceId),aws.ToString(r.EgressOnlyInternetGatewayId),aws.ToString(r.LocalGatewayId)}{if v!=""{return v}};return "unknown"}
func renderEC2Topology(cmd *cobra.Command, format string, v ec2Topology) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), v) }

	i := v.Instance
	var lines []string
	lines = append(lines,
		fmt.Sprintf("└── SUBNET  %s  [%s]", displayTopologyValue(firstTopologySubnetID(v.Network)), displayTopologyValue(firstTopologySubnetCIDR(v.Network))),
	)
	for index, n := range v.Network {
		if index > 0 {
			lines = append(lines, fmt.Sprintf("    └── SUBNET  %s  [%s]", displayTopologyValue(n.SubnetID), displayTopologyValue(n.SubnetCIDR)))
		}
		routeLines := []string{"ROUTE TABLE  " + displayTopologyValue(n.RouteTableID)}
		for _, route := range n.Routes {
			routeLines = append(routeLines, route.Destination+" → "+route.Target)
		}
		if len(n.Routes) == 1 { routeLines = append(routeLines, n.Routes[0].State) }
		if len(n.Routes) == 0 { routeLines = append(routeLines, "(no routes)") }
		aclLines := []string{"NETWORK ACL  " + displayTopologyValue(n.NetworkACLID)}
		inCount, outCount := 0, 0
		for _, rule := range n.ACLRules { if rule.Egress { outCount++ } else { inCount++ } }
		aclLines = append(aclLines, fmt.Sprintf("Inbound: %d rules", inCount), fmt.Sprintf("Outbound: %d rules", outCount))
		controls := joinTopologyColumns(colorTopologyPanel(topologyPanel("ROUTING", routeLines, 32), "42"), colorTopologyPanel(topologyPanel("NETWORK ACL", aclLines, 32), "214"))
		lines = append(lines, topologyPanel("SUBNET CONTROLS", controls, 72)...)
		lines = append(lines, "                 │", "                 ▼")
		eniLines := []string{"ENI  "+displayTopologyValue(n.ENIID), "Private: "+displayTopologyValue(n.PrivateIP), "Public:  "+displayTopologyValue(n.PublicIP)}
		lines = append(lines, topologyPanel("NETWORK INTERFACE", eniLines, 60)...)
		for _, group := range n.SecurityGroups {
			sgLines := []string{"ID: "+group.ID, fmt.Sprintf("Inbound: %d rules",len(group.Inbound)), fmt.Sprintf("Outbound: %d rules",len(group.Outbound))}
			lines = append(lines, topologyPanel("SECURITY GROUP  "+group.Name,sgLines,60)...)
		}
	}
	lines = append(lines, "                 │", "                 ▼")
	lines = append(lines, topologyPanel("EC2 INSTANCE", []string{
		i.InstanceID+"  ·  "+displayTopologyValue(i.Name),
		fmt.Sprintf("State: %s  ·  Type: %s",i.State,i.InstanceType),
	},60)...)
	volumeLines := []string{}
	for _, volume := range v.Volumes {
		volumeLines = append(volumeLines,fmt.Sprintf("%s  ·  %s  ·  %d GiB  ·  %s  ·  encrypted=%t",volume.VolumeID,volume.Device,volume.SizeGiB,volume.Type,volume.Encrypted))
	}
	if len(volumeLines)==0 { volumeLines=[]string{"No attached EBS volumes"} }
	lines = append(lines,topologyPanel("ATTACHED EBS VOLUMES",volumeLines,60)...)
	lines = append(lines,"", "Legend: route tables and NACLs are subnet controls; security groups attach to ENIs.")
	lines = append(lines,"Note: arrows show resource relationships, not guaranteed packet reachability.")
	return writeTopologyBox(cmd.OutOrStdout(),"VPC  "+displayTopologyValue(i.VPCID),lines)
}

func firstTopologySubnetID(network []ec2TopologyInterface) string { if len(network)==0{return "-"};return network[0].SubnetID }
func firstTopologySubnetCIDR(network []ec2TopologyInterface) string { if len(network)==0{return "-"};return network[0].SubnetCIDR }

func topologyPanel(title string, lines []string, width int) []string {
	inner := width - 2
	if inner < 12 { inner = 12 }

	// Give each resource type a distinct, consistent terminal color. Pad
	// content before styling so ANSI escape sequences never affect alignment.
	color := "39"
	switch {
	case strings.Contains(title, "ROUTING"):
		color = "42"
	case strings.Contains(title, "NETWORK ACL"):
		color = "214"
	case strings.Contains(title, "SUBNET CONTROLS"):
		color = "99"
	case strings.Contains(title, "NETWORK INTERFACE"):
		color = "45"
	case strings.Contains(title, "SECURITY GROUP"):
		color = "165"
	case strings.Contains(title, "EC2 INSTANCE"):
		color = "82"
	case strings.Contains(title, "EBS"):
		color = "220"
	}
	borderStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true)
	out := []string{
		borderStyle.Render("┌" + strings.Repeat("─", inner) + "┐"),
		borderStyle.Render("│") + " " + titleStyle.Render(padTopology(title, inner-2)) + " " + borderStyle.Render("│"),
		borderStyle.Render("├" + strings.Repeat("─", inner) + "┤"),
	}
	if len(lines) == 0 { lines = []string{"(none)"} }
	for _, line := range lines {
		out = append(out, borderStyle.Render("│")+" "+padTopology(line, inner-2)+" "+borderStyle.Render("│"))
	}
	return append(out, borderStyle.Render("└"+strings.Repeat("─", inner)+"┘"))
}
func colorTopologyPanel(lines []string, color string) []string {
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	out := make([]string, len(lines))
	for i, line := range lines { out[i] = style.Render(line) }
	return out
}
var topologyANSI = regexp.MustCompile("\x1b\\[[0-?]*[ -/]*[@-~]")

func padTopology(s string, width int) string {
	visible := topologyANSI.ReplaceAllString(s, "")
	if lipgloss.Width(visible) > width {
		visibleRunes := []rune(visible)
		if width > 1 { visible = string(visibleRunes[:width-1]) + "…" } else { visible = string(visibleRunes[:width]) }
		s = visible
	}
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(topologyANSI.ReplaceAllString(s, ""))))
}
func joinTopologyColumns(left,right []string) []string {
	height:=len(left);if len(right)>height{height=len(right)}
	out:=make([]string,0,height)
	for index:=0;index<height;index++ {
		l,r:="",""
		if index<len(left){l=left[index]}
		if index<len(right){r=right[index]}
		out=append(out,padTopology(l,32)+"  "+r)
	}
	return out
}

func displayTopologyValue(value string) string {
	if value == "" {
		return "-"
	}
	return value
}

func formatTopologySGRule(rule ec2SecurityGroupRule) string {
	protocol := rule.Protocol
	if protocol == "" || protocol == "-1" {
		protocol = "all"
	}
	ports := "all"
	if rule.FromPort != nil || rule.ToPort != nil {
		ports = fmt.Sprintf("%d-%d", aws.ToInt32(rule.FromPort), aws.ToInt32(rule.ToPort))
	}
	sources := append([]string{}, rule.Sources...)
	if len(sources) == 0 {
		sources = append(sources, "unspecified")
	}
	return fmt.Sprintf("%s ports=%s from/to=%s", protocol, ports, strings.Join(sources, ","))
}

func writeTopologyBox(w interface{ Write([]byte) (int, error) }, title string, lines []string) error {
	const maxWidth = 72 // Keep boxes within a typical 80-column terminal.
	if len(lines) == 0 {
		lines = []string{"(none)"}
	}
	width := lipgloss.Width(topologyANSI.ReplaceAllString(title, ""))
	for _, line := range lines {
		if n := lipgloss.Width(topologyANSI.ReplaceAllString(line, "")); n > width {
			width = n
		}
	}
	if width > maxWidth {
		width = maxWidth
	}
	borderStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	titleStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("81")).Bold(true)
	border := borderStyle.Render("┌" + strings.Repeat("─", width+2) + "┐")
	if _, err := fmt.Fprintln(w, border); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s %s %s\n", borderStyle.Render("│"), titleStyle.Render(fmt.Sprintf("%-*s", width, truncateTopologyLine(title, width))), borderStyle.Render("│")); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, borderStyle.Render("├"+strings.Repeat("─", width+2)+"┤")); err != nil {
		return err
	}
	for _, line := range lines {
		if _, err := fmt.Fprintf(w, "%s %s %s\n", borderStyle.Render("│"), padTopology(truncateTopologyLine(line, width), width), borderStyle.Render("│")); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, borderStyle.Render("└"+strings.Repeat("─", width+2)+"┘"))
	return err
}

func truncateTopologyLine(line string, width int) string {
	visible := topologyANSI.ReplaceAllString(line, "")
	if lipgloss.Width(visible) <= width { return line }
	runes := []rune(visible)
	if width <= 1 { return string(runes[:width]) }
	return string(runes[:width-1]) + "…"
}
