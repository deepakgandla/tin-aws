package cli

import (
	"testing"
	"context"

	tea "github.com/charmbracelet/bubbletea"
)

func sampleTopologyForTUI() ec2Topology {
	return ec2Topology{
		Instance: ec2InstanceInfo{InstanceID:"i-1",Name:"demo",State:"running",InstanceType:"t3.small"},
		Network: []ec2TopologyInterface{{
			ENIID:"eni-1",SubnetID:"subnet-1",SubnetCIDR:"10.0.1.0/24",RouteTableID:"rtb-1",
			Routes:[]ec2TopologyRoute{{Destination:"0.0.0.0/0",Target:"igw-1",State:"active"}},
			NetworkACLID:"acl-1",
			SecurityGroups:[]ec2TopologySecurityGroup{{ID:"sg-1",Name:"web",Inbound:[]ec2SecurityGroupRule{{Protocol:"tcp",Sources:[]string{"0.0.0.0/0"}}}}},
		}},
		Volumes:[]ec2TopologyVolume{{VolumeID:"vol-1",Device:"/dev/xvda",SizeGiB:20,Type:"gp3",Encrypted:true}},
		Findings:[]string{"Security group sg-1 has an inbound IPv4 rule open to 0.0.0.0/0."},
	}
}

func TestEC2TopologyVisibleNodesBySection(t *testing.T) {
	model:=newEC2TopologyModel(context.Background(),nil,"i-1",sampleTopologyForTUI())
	cases:=[]struct{section topologySection; wantKind string}{
		{topologyOverview,"EC2"},
		{topologyNetwork,"ROUTE TABLE"},
		{topologySecurity,"SECURITY GROUP"},
		{topologyStorage,"EBS"},
	}
	for _,tc:=range cases {
		model.section=tc.section
		nodes:=model.visibleNodes()
		found:=false
		for _,node:=range nodes { if node.Kind==tc.wantKind { found=true;break } }
		if !found { t.Errorf("section %v did not include %s",tc.section,tc.wantKind) }
	}
}

func TestEC2TopologySearchFiltersResources(t *testing.T) {
	model:=newEC2TopologyModel(t.Context(),nil,"i-1",sampleTopologyForTUI())
	model.section=topologyNetwork
	model.search="rtb-1"
	nodes:=model.visibleNodes()
	if len(nodes)!=1 || nodes[0].Kind!="ROUTE TABLE" { t.Fatalf("unexpected filtered nodes: %+v",nodes) }
}

func TestEC2TopologyTabNavigation(t *testing.T) {
	model:=newEC2TopologyModel(t.Context(),nil,"i-1",sampleTopologyForTUI())
	updated,_:=model.Update(tea.KeyMsg{Type:tea.KeyTab})
	got:=updated.(ec2TopologyModel)
	if got.section!=topologyNetwork { t.Fatalf("expected network section, got %v",got.section) }
	updated,_=got.Update(tea.KeyMsg{Type:tea.KeyRight})
	got=updated.(ec2TopologyModel)
	if got.section!=topologySecurity { t.Fatalf("expected security section, got %v",got.section) }
}
