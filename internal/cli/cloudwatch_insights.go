package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs/types"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type cloudWatchStartQueryAPI interface {
	StartQuery(context.Context,*cloudwatchlogs.StartQueryInput,...func(*cloudwatchlogs.Options))(*cloudwatchlogs.StartQueryOutput,error)
}
type cloudWatchGetQueryResultsAPI interface {
	GetQueryResults(context.Context,*cloudwatchlogs.GetQueryResultsInput,...func(*cloudwatchlogs.Options))(*cloudwatchlogs.GetQueryResultsOutput,error)
}

type cloudWatchInsightsQueryInfo struct {
	QueryID string `json:"query_id"`
	Status string `json:"status,omitempty"`
	Statistics *types.QueryStatistics `json:"statistics,omitempty"`
	Results []map[string]string `json:"results,omitempty"`
}

func newCloudWatchInsightsCommand(settings *config.Config)*cobra.Command{
	cmd:=&cobra.Command{Use:"insights",Short:"Run CloudWatch Logs Insights queries"}
	var query,startText,endText string
	var limit int32
	start:=&cobra.Command{Use:"start LOG_GROUP",Short:"Start a Logs Insights query",Long:"Starts an asynchronous CloudWatch Logs Insights query. Use 'cloudwatch insights results QUERY_ID' to retrieve its status and results. Requires logs:StartQuery.",Args:cobra.ExactArgs(1),RunE:func(cmd *cobra.Command,args []string)error{
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err};if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		from,err:=time.Parse(time.RFC3339,startText);if err!=nil{return fmt.Errorf("invalid --start-time: use RFC3339")}
		to,err:=time.Parse(time.RFC3339,endText);if err!=nil{return fmt.Errorf("invalid --end-time: use RFC3339")}
		if !from.Before(to){return fmt.Errorf("--start-time must be earlier than --end-time")}
		if limit<1||limit>10000{return fmt.Errorf("--limit must be between 1 and 10000")}
		id,err:=startCloudWatchInsightsQuery(cmd.Context(),cloudwatchlogs.NewFromConfig(cfg),args[0],query,from.Unix(),to.Unix(),limit);if err!=nil{return apperr.Wrap("start CloudWatch Logs Insights query",err)}
		return output.JSON(cmd.OutOrStdout(),cloudWatchInsightsQueryInfo{QueryID:id,Status:"Scheduled"})
	}}
	start.Flags().StringVar(&query,"query","","CloudWatch Logs Insights query text")
	_ = start.MarkFlagRequired("query")
	start.Flags().StringVar(&startText,"start-time","","Query start time in RFC3339 format")
	_ = start.MarkFlagRequired("start-time")
	start.Flags().StringVar(&endText,"end-time","","Query end time in RFC3339 format")
	_ = start.MarkFlagRequired("end-time")
	start.Flags().Int32Var(&limit,"limit",1000,"Maximum number of results (1-10000)")
	results:=&cobra.Command{Use:"results QUERY_ID",Short:"Get Logs Insights query status and results",Long:"Retrieves the current status and results for a query ID. Requires logs:GetQueryResults.",Args:cobra.ExactArgs(1),RunE:func(cmd *cobra.Command,args []string)error{
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err};if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		info,err:=getCloudWatchInsightsResults(cmd.Context(),cloudwatchlogs.NewFromConfig(cfg),args[0]);if err!=nil{return apperr.Wrap("get CloudWatch Logs Insights results",err)}
		return output.JSON(cmd.OutOrStdout(),info)
	}}
	cmd.AddCommand(start,results)
	return cmd
}

func startCloudWatchInsightsQuery(ctx context.Context,client cloudWatchStartQueryAPI,group,query string,start,end int64,limit int32)(string,error){
	result,err:=client.StartQuery(ctx,&cloudwatchlogs.StartQueryInput{LogGroupName:aws.String(group),QueryString:aws.String(query),StartTime:aws.Int64(start),EndTime:aws.Int64(end),Limit:aws.Int32(limit)})
	if err!=nil{return "",fmt.Errorf("start query: %w",err)}
	return aws.ToString(result.QueryId),nil
}

func getCloudWatchInsightsResults(ctx context.Context,client cloudWatchGetQueryResultsAPI,id string)(cloudWatchInsightsQueryInfo,error){
	result,err:=client.GetQueryResults(ctx,&cloudwatchlogs.GetQueryResultsInput{QueryId:aws.String(id)})
	if err!=nil{return cloudWatchInsightsQueryInfo{},fmt.Errorf("get query results: %w",err)}
	info:=cloudWatchInsightsQueryInfo{QueryID:id,Status:string(result.Status),Statistics:result.Statistics,Results:make([]map[string]string,0,len(result.Results))}
	for _,row:=range result.Results{item:=make(map[string]string,len(row));for _,field:=range row{item[aws.ToString(field.Field)]=aws.ToString(field.Value)};info.Results=append(info.Results,item)}
	return info,nil
}
