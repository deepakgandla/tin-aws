package cli

import (
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type serviceStatus struct { Service string `json:"service"`; Status string `json:"status"` }

var plannedServices = []serviceStatus{
	{Service:"EC2",Status:"partial: interactive instance operations, instance resource inspection, health diagnostics, console output, security groups, EBS volumes, snapshots, network interfaces and EC2 network topology"},
	{Service:"S3",Status:"partial: interactive bucket and nested object browser, bounded in-terminal text preview, object metadata, version history, object tags and security analysis"},
	{Service:"IAM",Status:"planned"},
	{Service:"VPC",Status:"planned"},
	{Service:"RDS",Status:"partial: interactive DB instance browser"},
	{Service:"Lambda",Status:"planned"},
	{Service:"CloudWatch",Status:"partial: metric alarms, log group inventory, log event search and Logs Insights queries"},
	{Service:"OpenSearch",Status:"planned"},
	{Service:"MSK",Status:"partial: provisioned and serverless cluster inventory, configuration, broker, topic, consumer group and consumer lag inspection"},
	{Service:"Kinesis",Status:"planned"},
}

func newServicesCommand(settings *config.Config)*cobra.Command{
	return &cobra.Command{Use:"services",Short:"List AWS service modules in the tin roadmap",Args:cobra.NoArgs,RunE:func(cmd *cobra.Command,args []string)error{
		if settings.Output=="json"{return output.JSON(cmd.OutOrStdout(),plannedServices)}
		rows:=make([][]string,0,len(plannedServices));for _,item:=range plannedServices{rows=append(rows,[]string{item.Service,item.Status})}
		return output.Table(cmd.OutOrStdout(),[]string{"SERVICE","STATUS"},rows)
	}}
}
