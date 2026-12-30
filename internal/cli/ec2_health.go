package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type ec2InstanceHealthAPI interface {
	DescribeInstanceStatus(context.Context, *ec2.DescribeInstanceStatusInput, ...func(*ec2.Options)) (*ec2.DescribeInstanceStatusOutput, error)
}

type ec2InstanceHealthInfo struct {
	InstanceID string `json:"instance_id"`
	InstanceState string `json:"instance_state"`
	InstanceStatus string `json:"instance_status"`
	SystemStatus string `json:"system_status"`
	Events []ec2HealthEvent `json:"scheduled_events,omitempty"`
}

type ec2HealthEvent struct {
	Code string `json:"code,omitempty"`
	Description string `json:"description,omitempty"`
	NotBefore *time.Time `json:"not_before,omitempty"`
	NotAfter *time.Time `json:"not_after,omitempty"`
}

func newEC2HealthCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{Use:"health INSTANCE_ID", Short:"Check EC2 instance and system status checks", Long:"Reports EC2 instance reachability, underlying system status and scheduled events. Requires ec2:DescribeInstanceStatus.", Args:cobra.ExactArgs(1), RunE:func(cmd *cobra.Command,args []string) error {
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err}
		if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		info,err:=inspectEC2InstanceHealth(cmd.Context(),ec2.NewFromConfig(cfg),args[0]);if err!=nil{return apperr.Wrap("inspect EC2 instance health",err)}
		return renderEC2InstanceHealth(cmd,settings.Output,info)
	}}
}

func inspectEC2InstanceHealth(ctx context.Context,client ec2InstanceHealthAPI,instanceID string)(ec2InstanceHealthInfo,error){
	result,err:=client.DescribeInstanceStatus(ctx,&ec2.DescribeInstanceStatusInput{InstanceIds:[]string{instanceID},IncludeAllInstances:aws.Bool(true)})
	if err!=nil{return ec2InstanceHealthInfo{},fmt.Errorf("describe instance status: %w",err)}
	if len(result.InstanceStatuses)==0{return ec2InstanceHealthInfo{InstanceID:instanceID,InstanceState:"not_found_or_not_visible",InstanceStatus:"unknown",SystemStatus:"unknown"},nil}
	status:=result.InstanceStatuses[0]
	info:=ec2InstanceHealthInfo{InstanceID:instanceID,InstanceState:"unknown",InstanceStatus:"unknown",SystemStatus:"unknown",Events:[]ec2HealthEvent{}}\n\tif status.InstanceState!=nil{info.InstanceState=string(status.InstanceState.Name)}\n\tif status.InstanceStatus!=nil{info.InstanceStatus=string(status.InstanceStatus.Status)}\n\tif status.SystemStatus!=nil{info.SystemStatus=string(status.SystemStatus.Status)}
	for _,event:=range status.Events{info.Events=append(info.Events,ec2HealthEvent{Code:string(event.Code),Description:aws.ToString(event.Description),NotBefore:event.NotBefore,NotAfter:event.NotAfter})}
	return info,nil
}

func renderEC2InstanceHealth(cmd *cobra.Command,format string,info ec2InstanceHealthInfo)error{
	if format=="json"{return output.JSON(cmd.OutOrStdout(),info)}
	rows:=[][]string{{"Instance ID",info.InstanceID},{"Instance state",info.InstanceState},{"Instance status check",info.InstanceStatus},{"System status check",info.SystemStatus}}
	if err:=output.Table(cmd.OutOrStdout(),[]string{"CHECK","RESULT"},rows);err!=nil{return err}
	if len(info.Events)==0{return nil}
	eventRows:=make([][]string,0,len(info.Events))
	for _,event:=range info.Events{before,after:="","";if event.NotBefore!=nil{before=event.NotBefore.Format(time.RFC3339)};if event.NotAfter!=nil{after=event.NotAfter.Format(time.RFC3339)};eventRows=append(eventRows,[]string{event.Code,event.Description,before,after})}
	if _,err:=fmt.Fprintln(cmd.OutOrStdout(),"\nScheduled events");err!=nil{return err}
	return output.Table(cmd.OutOrStdout(),[]string{"CODE","DESCRIPTION","NOT BEFORE","NOT AFTER"},eventRows)
}
