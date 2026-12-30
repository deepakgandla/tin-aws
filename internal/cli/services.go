package cli

import (
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type serviceStatus struct { Service string `json:"service"`; Status string `json:"status"` }

var plannedServices = []serviceStatus{
	{Service:"EC2",Status:"partial: interactive instance operations, instance resource inspection, security groups, EBS volumes, snapshots, network interfaces"},
	{Service:"S3",Status:"partial: interactive bucket browser, configuration details, object inventory and metadata inspection"},
	{Service:"IAM",Status:"planned"},
	{Service:"VPC",Status:"planned"},
	{Service:"RDS",Status:"partial: interactive DB instance browser"},
	{Service:"Lambda",Status:"planned"},
	{Service:"CloudWatch",Status:"partial: metric alarms, log group inventory and log event search"},
	{Service:"OpenSearch",Status:"planned"},
	{Service:"MSK",Status:"planned"},
	{Service:"Kinesis",Status:"planned"},
}

func newServicesCommand(settings *config.Config)*cobra.Command{
	return &cobra.Command{Use:"services",Short:"List AWS service modules in the tin roadmap",Args:cobra.NoArgs,RunE:func(cmd *cobra.Command,args []string)error{
		if settings.Output=="json"{return output.JSON(cmd.OutOrStdout(),plannedServices)}
		rows:=make([][]string,0,len(plannedServices));for _,item:=range plannedServices{rows=append(rows,[]string{item.Service,item.Status})}
		return output.Table(cmd.OutOrStdout(),[]string{"SERVICE","STATUS"},rows)
	}}
}
