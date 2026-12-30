package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type cloudWatchFilterLogEventsAPI interface {
	FilterLogEvents(context.Context,*cloudwatchlogs.FilterLogEventsInput,...func(*cloudwatchlogs.Options))(*cloudwatchlogs.FilterLogEventsOutput,error)
}

type cloudWatchLogEventInfo struct {
	Timestamp *int64 `json:"timestamp,omitempty"`
	IngestionTime *int64 `json:"ingestion_time,omitempty"`
	LogStreamName string `json:"log_stream_name,omitempty"`
	EventID string `json:"event_id,omitempty"`
	Message string `json:"message"`
}

func newCloudWatchLogEventsCommand(settings *config.Config)*cobra.Command{
	var pattern,streamPrefix string
	var startText,endText string
	var limit int32
	cmd:=&cobra.Command{Use:"events LOG_GROUP",Short:"Search CloudWatch log events",Long:"Retrieves log events from a log group, optionally filtered by pattern, stream prefix and RFC3339 time bounds. Requires logs:FilterLogEvents.",Args:cobra.ExactArgs(1),RunE:func(cmd *cobra.Command,args []string)error{
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err}
		if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		var start,end *int64
		if startText!=""{parsed,e:=time.Parse(time.RFC3339,startText);if e!=nil{return fmt.Errorf("invalid --start-time: use RFC3339, for example 2026-12-30T10:00:00Z")};ms:=parsed.UnixMilli();start=&ms}
		if endText!=""{parsed,e:=time.Parse(time.RFC3339,endText);if e!=nil{return fmt.Errorf("invalid --end-time: use RFC3339, for example 2026-12-30T11:00:00Z")};ms:=parsed.UnixMilli();end=&ms}
		if start!=nil&&end!=nil&&*start>*end{return fmt.Errorf("--start-time must be earlier than or equal to --end-time")}
		items,err:=listCloudWatchLogEvents(cmd.Context(),cloudwatchlogs.NewFromConfig(cfg),args[0],pattern,streamPrefix,start,end,limit)
		if err!=nil{return apperr.Wrap("search CloudWatch log events",err)}
		return renderCloudWatchLogEvents(cmd,settings.Output,items)
	}}
	cmd.Flags().StringVar(&pattern,"filter-pattern","","CloudWatch Logs filter pattern")
	cmd.Flags().StringVar(&streamPrefix,"stream-prefix","","Only search log streams with this prefix")
	cmd.Flags().StringVar(&startText,"start-time","","Start time in RFC3339 format")
	cmd.Flags().StringVar(&endText,"end-time","","End time in RFC3339 format")
	cmd.Flags().Int32Var(&limit,"limit",1000,"Maximum number of matching events to return (1-10000)")
	return cmd
}

func listCloudWatchLogEvents(ctx context.Context,client cloudWatchFilterLogEventsAPI,group,pattern,streamPrefix string,start,end *int64,limit int32)([]cloudWatchLogEventInfo,error){
	if limit<1||limit>10000{return nil,fmt.Errorf("limit must be between 1 and 10000")}
	var filter,stream *string
	if pattern!=""{filter=aws.String(pattern)}
	if streamPrefix!=""{stream=aws.String(streamPrefix)}
	input:=&cloudwatchlogs.FilterLogEventsInput{LogGroupName:aws.String(group),FilterPattern:filter,LogStreamNamePrefix:stream,StartTime:start,EndTime:end,Limit:aws.Int32(limit)}
	items:=make([]cloudWatchLogEventInfo,0)
	for len(items)<int(limit){
		remaining:=int32(int(limit)-len(items));input.Limit=aws.Int32(remaining)
		page,err:=client.FilterLogEvents(ctx,input);if err!=nil{return nil,fmt.Errorf("filter log events: %w",err)}
		for _,event:=range page.Events{items=append(items,cloudWatchLogEventInfo{Timestamp:event.Timestamp,IngestionTime:event.IngestionTime,LogStreamName:aws.ToString(event.LogStreamName),EventID:aws.ToString(event.EventId),Message:aws.ToString(event.Message)});if len(items)>=int(limit){break}}
		if page.NextToken==nil||aws.ToString(page.NextToken)==""||aws.ToString(page.NextToken)==aws.ToString(input.NextToken){break}
		input.NextToken=page.NextToken
	}
	return items,nil
}

func renderCloudWatchLogEvents(cmd *cobra.Command,format string,items []cloudWatchLogEventInfo)error{
	if format=="json"{return output.JSON(cmd.OutOrStdout(),items)}
	rows:=make([][]string,0,len(items));for _,v:=range items{timestamp:="";if v.Timestamp!=nil{timestamp=time.UnixMilli(*v.Timestamp).UTC().Format(time.RFC3339Nano)};rows=append(rows,[]string{timestamp,v.LogStreamName,v.Message})}
	return output.Table(cmd.OutOrStdout(),[]string{"TIMESTAMP","LOG STREAM","MESSAGE"},rows)
}
