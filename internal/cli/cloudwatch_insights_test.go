package cli

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
)

type fakeStartInsights struct{out *cloudwatchlogs.StartQueryOutput;input *cloudwatchlogs.StartQueryInput}
func(f *fakeStartInsights)StartQuery(_ context.Context,in *cloudwatchlogs.StartQueryInput,_ ...func(*cloudwatchlogs.Options))(*cloudwatchlogs.StartQueryOutput,error){f.input=in;return f.out,nil}
type fakeGetInsights struct{out *cloudwatchlogs.GetQueryResultsOutput}
func(f fakeGetInsights)GetQueryResults(context.Context,*cloudwatchlogs.GetQueryResultsInput,...func(*cloudwatchlogs.Options))(*cloudwatchlogs.GetQueryResultsOutput,error){return f.out,nil}

func TestStartCloudWatchInsightsQuery(t *testing.T){
	client:=&fakeStartInsights{out:&cloudwatchlogs.StartQueryOutput{QueryId:aws.String("query-123")}}
	id,err:=startCloudWatchInsightsQuery(context.Background(),client,"/app","fields @message",100,200,500);if err!=nil{t.Fatal(err)}
	if id!="query-123"||aws.ToString(client.input.LogGroupName)!="/app"||aws.ToInt64(client.input.StartTime)!=100||aws.ToInt32(client.input.Limit)!=500{t.Fatalf("unexpected start query: id=%s input=%+v",id,client.input)}
}
func TestGetCloudWatchInsightsResults(t *testing.T){
	client:=fakeGetInsights{out:&cloudwatchlogs.GetQueryResultsOutput{Status:types.QueryStatusComplete,Results:[][]types.ResultField{{{Field:aws.String("@message"),Value:aws.String("hello")}}}}}
	got,err:=getCloudWatchInsightsResults(context.Background(),client,"query-123");if err!=nil{t.Fatal(err)}
	if got.QueryID!="query-123"||got.Status!="Complete"||len(got.Results)!=1||got.Results[0]["@message"]!="hello"{t.Fatalf("unexpected query result: %+v",got)}
}
