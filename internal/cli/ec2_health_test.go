package cli

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

type fakeEC2HealthClient struct{out *ec2.DescribeInstanceStatusOutput;input *ec2.DescribeInstanceStatusInput}
func(f *fakeEC2HealthClient)DescribeInstanceStatus(_ context.Context,in *ec2.DescribeInstanceStatusInput,_ ...func(*ec2.Options))(*ec2.DescribeInstanceStatusOutput,error){f.input=in;return f.out,nil}

func TestInspectEC2InstanceHealthMapsStatusAndEvents(t *testing.T){
	client:=&fakeEC2HealthClient{out:&ec2.DescribeInstanceStatusOutput{InstanceStatuses:[]types.InstanceStatus{{InstanceId:aws.String("i-123"),InstanceState:&types.InstanceState{Name:types.InstanceStateNameRunning},InstanceStatus:&types.InstanceStatusSummary{Status:types.SummaryStatusOk},SystemStatus:&types.InstanceStatusSummary{Status:types.SummaryStatusImpaired},Events:[]types.InstanceStatusEvent{{Code:types.EventCodeInstanceReboot,Description:aws.String("Scheduled reboot")}}}}}}
	got,err:=inspectEC2InstanceHealth(context.Background(),client,"i-123");if err!=nil{t.Fatal(err)}
	if !aws.ToBool(client.input.IncludeAllInstances)||client.input.InstanceIds[0]!="i-123"{t.Fatalf("unexpected request: %+v",client.input)}
	if got.InstanceState!="running"||got.InstanceStatus!="ok"||got.SystemStatus!="impaired"||len(got.Events)!=1||got.Events[0].Description!="Scheduled reboot"{t.Fatalf("unexpected health details: %+v",got)}
}
