package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	tea "github.com/charmbracelet/bubbletea"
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
	var plain bool
	cmd := &cobra.Command{
		Use: "topology INSTANCE_ID",
		Short: "Explore an EC2 instance's network topology and attached resources",
		Long: "Builds a read-only topology of an EC2 instance's ENIs, subnets, route tables, network ACLs, security groups and EBS volumes. In an interactive terminal, opens a navigable explorer. Use --plain for the text report or --output json for automation.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil { return err }
			if cfg.Region == "" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
			client := ec2.NewFromConfig(cfg)
			result, err := buildEC2Topology(cmd.Context(), client, args[0])
			if err != nil { return apperr.Wrap("build EC2 topology", err) }
			if settings.Output != "json" && !plain && isInteractiveTerminal() {
				program := tea.NewProgram(newEC2TopologyModel(cmd.Context(), client, args[0], result), tea.WithAltScreen(), tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.OutOrStdout()))
				_, err := program.Run()
				return err
			}
			return renderEC2Topology(cmd, settings.Output, result)
		},
	}
	cmd.Flags().BoolVar(&plain, "plain", false, "print the static text topology report instead of opening the interactive explorer")
	return cmd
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
	if format == "json" {
		return output.JSON(cmd.OutOrStdout(), v)
	}

	w := cmd.OutOrStdout()
	i := v.Instance
	if err := writeTopologyBox(w, "EC2 INSTANCE", []string{
		fmt.Sprintf("%s  %s", i.InstanceID, i.Name),
		fmt.Sprintf("State: %s   Type: %s", i.State, i.InstanceType),
		fmt.Sprintf("VPC: %s", i.VPCID),
	}); err != nil {
		return err
	}

	for index, n := range v.Network {
		if _, err := fmt.Fprintf(w, "\nNETWORK PATH %d\n", index+1); err != nil {
			return err
		}
		routeSummary := "No route table found"
		if n.RouteTableID != "" {
			routeSummary = "Route table " + n.RouteTableID
		}
		aclSummary := "No network ACL found"
		if n.NetworkACLID != "" {
			aclSummary = "Network ACL " + n.NetworkACLID
		}
		steps := []string{
			"NETWORK DESTINATION / GATEWAY",
			"        ↓",
			routeSummary,
			"        ↓",
			fmt.Sprintf("SUBNET  %s  [%s]", n.SubnetID, n.SubnetCIDR),
			"        ↓",
			aclSummary,
			"        ↓",
			fmt.Sprintf("NETWORK INTERFACE  %s", n.ENIID),
			fmt.Sprintf("Private IP: %s   Public IP: %s", displayTopologyValue(n.PrivateIP), displayTopologyValue(n.PublicIP)),
			"        ↓",
			fmt.Sprintf("EC2 INSTANCE  %s", i.InstanceID),
		}
		if err := writeTopologyBox(w, "NETWORK FLOW", steps); err != nil {
			return err
		}

		if len(n.Routes) > 0 {
			lines := []string{}
			for _, r := range n.Routes {
				lines = append(lines, fmt.Sprintf("%-20s → %-24s (%s)", r.Destination, r.Target, r.State))
			}
			if err := writeTopologyBox(w, "ROUTE TABLE "+n.RouteTableID, lines); err != nil {
				return err
			}
		}
		if len(n.ACLRules) > 0 {
			lines := []string{}
			for _, r := range n.ACLRules {
				direction := "IN"
				if r.Egress {
					direction = "OUT"
				}
				port := r.PortRange
				if port == "" {
					port = "all"
				}
				lines = append(lines, fmt.Sprintf("#%-4d %-3s %-6s %-8s %-20s %s", r.Number, direction, r.Protocol, r.RuleAction, r.CIDR, port))
			}
			if err := writeTopologyBox(w, "NETWORK ACL "+n.NetworkACLID, lines); err != nil {
				return err
			}
		}
		if len(n.SecurityGroups) > 0 {
			for _, g := range n.SecurityGroups {
				lines := []string{fmt.Sprintf("ID: %s", g.ID), fmt.Sprintf("Inbound rules: %d", len(g.Inbound)), fmt.Sprintf("Outbound rules: %d", len(g.Outbound))}
				for _, r := range g.Inbound {
					lines = append(lines, "IN  "+formatTopologySGRule(r))
				}
				for _, r := range g.Outbound {
					lines = append(lines, "OUT "+formatTopologySGRule(r))
				}
				if err := writeTopologyBox(w, "SECURITY GROUP "+g.Name, lines); err != nil {
					return err
				}
			}
		} else if err := writeTopologyBox(w, "SECURITY GROUPS", []string{"No security groups returned"}); err != nil {
			return err
		}
	}

	volumeLines := []string{}
	for _, volume := range v.Volumes {
		volumeLines = append(volumeLines, fmt.Sprintf("%s  %s  %d GiB  %s  encrypted=%t  %s", volume.VolumeID, volume.Device, volume.SizeGiB, volume.Type, volume.Encrypted, volume.State))
	}
	if len(volumeLines) == 0 {
		volumeLines = append(volumeLines, "No attached EBS volumes")
	}
	if err := writeTopologyBox(w, "ATTACHED EBS VOLUMES", volumeLines); err != nil {
		return err
	}

	if err := writeTopologyBox(w, "FINDINGS", v.Findings); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "Note: path arrows show the configured network components, not a guaranteed reachability verdict.")
	return err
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
	width := len([]rune(title))
	for _, line := range lines {
		if n := len([]rune(line)); n > width {
			width = n
		}
	}
	if width > maxWidth {
		width = maxWidth
	}
	border := "┌" + strings.Repeat("─", width+2) + "┐"
	if _, err := fmt.Fprintln(w, border); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "│ %-*s │\n", width, truncateTopologyLine(title, width)); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, "├"+strings.Repeat("─", width+2)+"┤"); err != nil {
		return err
	}
	for _, line := range lines {
		if _, err := fmt.Fprintf(w, "│ %-*s │\n", width, truncateTopologyLine(line, width)); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w, "└"+strings.Repeat("─", width+2)+"┘")
	return err
}

func truncateTopologyLine(line string, width int) string {
	runes := []rune(line)
	if len(runes) <= width {
		return line
	}
	if width <= 1 {
		return string(runes[:width])
	}
	return string(runes[:width-1]) + "…"
}
