package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
)

type fakeCloudWatchLogsClient struct{pages []*cloudwatchlogs.DescribeLogGroupsOutput;err error;calls int;inputs []*cloudwatchlogs.DescribeLogGroupsInput}
func(f *fakeCloudWatchLogsClient)DescribeLogGroups(_ context.Context,in *cloudwatchlogs.DescribeLogGroupsInput,_ ...func(*cloudwatchlogs.Options))(*cloudwatchlogs.DescribeLogGroupsOutput,error){f.calls++;f.inputs=append(f.inputs,in);if f.err!=nil{return nil,f.err};return f.pages[f.calls-1],nil}

func TestListCloudWatchLogGroupsPaginatesAndMaps(t *testing.T){
	retention:=int32(30)
	client:=&fakeCloudWatchLogsClient{pages:[]*cloudwatchlogs.DescribeLogGroupsOutput{
		{LogGroups:[]types.LogGroup{{LogGroupName:aws.String("/aws/lambda/api"),Arn:aws.String("arn:aws:logs:region:account:log-group:/aws/lambda/api"),RetentionInDays:&retention,StoredBytes:aws.Int64(1024),MetricFilterCount:aws.Int32(2),SubscriptionFilterCount:aws.Int32(1),KmsKeyId:aws.String("key-1"),CreationTime:aws.Int64(123)}},NextToken:aws.String("next")},
		{LogGroups:[]types.LogGroup{{LogGroupName:aws.String("/application/worker")}}},
	}}
	got,err:=listCloudWatchLogGroups(context.Background(),client,"/aws/");if err!=nil{t.Fatal(err)}
	if len(got)!=2||got[0].Name!="/aws/lambda/api"||got[0].StoredBytes!=1024||got[0].RetentionDays==nil||*got[0].RetentionDays!=30||got[0].SubscriptionFilterCount!=1||got[1].Name!="/application/worker"{t.Fatalf("unexpected log groups: %+v",got)}
	if client.calls!=2||aws.ToString(client.inputs[0].LogGroupNamePrefix)!="/aws/"||aws.ToString(client.inputs[1].NextToken)!="next"{t.Fatalf("pagination/prefix mismatch: %+v",client.inputs)}
}
func TestListCloudWatchLogGroupsReturnsAPIError(t *testing.T){want:=errors.New("denied");_,err:=listCloudWatchLogGroups(context.Background(),&fakeCloudWatchLogsClient{err:want},"");if !errors.Is(err,want){t.Fatalf("error=%v",err)}}
