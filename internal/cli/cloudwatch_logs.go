package cli

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudwatchlogs"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type cloudWatchDescribeLogGroupsAPI interface {
	DescribeLogGroups(context.Context,*cloudwatchlogs.DescribeLogGroupsInput,...func(*cloudwatchlogs.Options))(*cloudwatchlogs.DescribeLogGroupsOutput,error)
}

type cloudWatchLogGroupInfo struct {
	Name string `json:"name"`
	ARN string `json:"arn,omitempty"`
	RetentionDays *int32 `json:"retention_days,omitempty"`
	StoredBytes int64 `json:"stored_bytes"`
	MetricFilterCount int32 `json:"metric_filter_count"`
	SubscriptionFilterCount int32 `json:"subscription_filter_count"`
	KMSKeyID string `json:"kms_key_id,omitempty"`
	CreationTimeMillis int64 `json:"creation_time_millis,omitempty"`
}

func newCloudWatchLogGroupsCommand(settings *config.Config)*cobra.Command{
	var prefix string
	cmd:=&cobra.Command{Use:"log-groups",Short:"List CloudWatch log groups",Long:"Lists CloudWatch Logs groups and key configuration metadata. Requires logs:DescribeLogGroups.",Args:cobra.NoArgs,RunE:func(cmd *cobra.Command,args []string)error{
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err}
		if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		items,err:=listCloudWatchLogGroups(cmd.Context(),cloudwatchlogs.NewFromConfig(cfg),prefix);if err!=nil{return apperr.Wrap("list CloudWatch log groups",err)}
		return renderCloudWatchLogGroups(cmd,settings.Output,items)
	}}
	cmd.Flags().StringVar(&prefix,"prefix","","Only list log groups whose names begin with this prefix")
	return cmd
}

func listCloudWatchLogGroups(ctx context.Context,client cloudWatchDescribeLogGroupsAPI,prefix string)([]cloudWatchLogGroupInfo,error){
	input:=&cloudwatchlogs.DescribeLogGroupsInput{LogGroupNamePrefix:aws.String(prefix),Limit:aws.Int32(50)}
	items:=make([]cloudWatchLogGroupInfo,0)
	for{page,err:=client.DescribeLogGroups(ctx,input);if err!=nil{return nil,fmt.Errorf("describe log groups: %w",err)}
		for _,g:=range page.LogGroups{items=append(items,cloudWatchLogGroupInfo{Name:aws.ToString(g.LogGroupName),ARN:aws.ToString(g.Arn),RetentionDays:g.RetentionInDays,StoredBytes:aws.ToInt64(g.StoredBytes),MetricFilterCount:aws.ToInt32(g.MetricFilterCount),SubscriptionFilterCount:aws.ToInt32(g.SubscriptionFilterCount),KMSKeyID:aws.ToString(g.KmsKeyId),CreationTimeMillis:aws.ToInt64(g.CreationTime)})}
		if page.NextToken==nil||aws.ToString(page.NextToken)==""{break};input.NextToken=page.NextToken
	}
	return items,nil
}

func renderCloudWatchLogGroups(cmd *cobra.Command,format string,items []cloudWatchLogGroupInfo)error{
	if format=="json"{return output.JSON(cmd.OutOrStdout(),items)}
	rows:=make([][]string,0,len(items));for _,v:=range items{retention:="Never expire";if v.RetentionDays!=nil{retention=fmt.Sprintf("%d days",*v.RetentionDays)};rows=append(rows,[]string{v.Name,retention,fmt.Sprint(v.StoredBytes),fmt.Sprint(v.MetricFilterCount),fmt.Sprint(v.SubscriptionFilterCount),v.KMSKeyID})}
	return output.Table(cmd.OutOrStdout(),[]string{"LOG GROUP","RETENTION","STORED BYTES","METRIC FILTERS","SUBSCRIPTION FILTERS","KMS KEY"},rows)
}
