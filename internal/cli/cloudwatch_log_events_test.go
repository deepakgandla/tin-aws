package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
)

type fakeCloudWatchFilterEventsClient struct{pages []*cloudwatchlogs.FilterLogEventsOutput;err error;calls int;inputs []*cloudwatchlogs.FilterLogEventsInput}
func(f *fakeCloudWatchFilterEventsClient)FilterLogEvents(_ context.Context,in *cloudwatchlogs.FilterLogEventsInput,_ ...func(*cloudwatchlogs.Options))(*cloudwatchlogs.FilterLogEventsOutput,error){f.calls++;f.inputs=append(f.inputs,in);if f.err!=nil{return nil,f.err};return f.pages[f.calls-1],nil}

func TestListCloudWatchLogEventsPaginatesAndMaps(t *testing.T){
	start:=int64(1000);end:=int64(9000)
	client:=&fakeCloudWatchFilterEventsClient{pages:[]*cloudwatchlogs.FilterLogEventsOutput{
		{Events:[]types.FilteredLogEvent{{Timestamp:aws.Int64(2000),IngestionTime:aws.Int64(2500),LogStreamName:aws.String("stream-a"),EventId:aws.String("event-1"),Message:aws.String("request started")}},NextToken:aws.String("next")},
		{Events:[]types.FilteredLogEvent{{Timestamp:aws.Int64(3000),LogStreamName:aws.String("stream-b"),Message:aws.String("request completed")}}},
	}}
	got,err:=listCloudWatchLogEvents(context.Background(),client,"/aws/lambda/api","ERROR","stream-",&start,&end,2);if err!=nil{t.Fatal(err)}
	if len(got)!=2||got[0].Message!="request started"||got[0].LogStreamName!="stream-a"||got[1].Message!="request completed"{t.Fatalf("unexpected events: %+v",got)}
	if client.calls!=2||aws.ToString(client.inputs[0].LogGroupName)!="/aws/lambda/api"||aws.ToString(client.inputs[0].FilterPattern)!="ERROR"||aws.ToString(client.inputs[1].NextToken)!="next"{t.Fatalf("unexpected pagination inputs: %+v",client.inputs)}
	if aws.ToInt32(client.inputs[1].Limit)!=1{t.Fatalf("second page limit=%d, want 1",aws.ToInt32(client.inputs[1].Limit))}
}
func TestListCloudWatchLogEventsValidatesLimit(t *testing.T){_,err:=listCloudWatchLogEvents(context.Background(),&fakeCloudWatchFilterEventsClient{},"group","","",nil,nil,0);if err==nil{t.Fatal("expected limit validation error")}}
func TestListCloudWatchLogEventsReturnsAPIError(t *testing.T){want:=errors.New("denied");_,err:=listCloudWatchLogEvents(context.Background(),&fakeCloudWatchFilterEventsClient{err:want},"group","","",nil,nil,10);if !errors.Is(err,want){t.Fatalf("error=%v",err)}}
