package cli

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafka"
	"github.com/aws/aws-sdk-go-v2/service/kafka/types"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type mskListAPI interface {
	ListClustersV2(context.Context, *kafka.ListClustersV2Input, ...func(*kafka.Options)) (*kafka.ListClustersV2Output, error)
}

type mskDescribeAPI interface {
	DescribeClusterV2(context.Context, *kafka.DescribeClusterV2Input, ...func(*kafka.Options)) (*kafka.DescribeClusterV2Output, error)
}

type mskClusterInfo struct {
	Name string `json:"name"`
	ARN string `json:"arn"`
	State string `json:"state"`
	Type string `json:"type"`
	KafkaVersion string `json:"kafka_version,omitempty"`
	BrokerCount int32 `json:"broker_count,omitempty"`
	BrokerInstanceType string `json:"broker_instance_type,omitempty"`
	BrokerStorageGiB int32 `json:"broker_storage_gib,omitempty"`
	Authentication []string `json:"authentication,omitempty"`
	EncryptionAtRest bool `json:"encryption_at_rest"`
	KMSKeyARN string `json:"kms_key_arn,omitempty"`
	ClientBrokerEncryption string `json:"client_broker_encryption,omitempty"`
	InClusterEncryption bool `json:"in_cluster_encryption"`
	EnhancedMonitoring string `json:"enhanced_monitoring,omitempty"`
	StorageMode string `json:"storage_mode,omitempty"`
	Subnets []string `json:"subnets,omitempty"`
}

func newMSKCommand(settings *config.Config) *cobra.Command {
	cmd := &cobra.Command{Use:"msk",Short:"Inspect Amazon MSK clusters"}
	var namePrefix string
	clusters := &cobra.Command{Use:"clusters",Short:"List MSK provisioned and serverless clusters",Long:"Lists MSK clusters in the selected region. Requires kafka:ListClustersV2.",Args:cobra.NoArgs,RunE:func(cmd *cobra.Command,args []string)error{
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err}
		if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		items,err:=listMSKClusters(cmd.Context(),kafka.NewFromConfig(cfg),namePrefix);if err!=nil{return apperr.Wrap("list MSK clusters",err)}
		return renderMSKClusters(cmd,settings.Output,items)
	}}
	clusters.Flags().StringVar(&namePrefix,"name-prefix","","Filter clusters by name prefix")
	describe := &cobra.Command{Use:"describe CLUSTER_ARN",Short:"Inspect MSK cluster broker, Kafka, authentication and encryption configuration",Long:"Describes a provisioned or serverless MSK cluster. Requires kafka:DescribeClusterV2.",Args:cobra.ExactArgs(1),RunE:func(cmd *cobra.Command,args []string)error{
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err}
		if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		info,err:=describeMSKCluster(cmd.Context(),kafka.NewFromConfig(cfg),args[0]);if err!=nil{return apperr.Wrap("describe MSK cluster",err)}
		return renderMSKCluster(cmd,settings.Output,info)
	}}
	cmd.AddCommand(clusters,describe)
	return cmd
}

func listMSKClusters(ctx context.Context,client mskListAPI,prefix string)([]mskClusterInfo,error){
	input:=&kafka.ListClustersV2Input{MaxResults:aws.Int32(100)}
	if prefix!=""{input.ClusterNameFilter=aws.String(prefix)}
	items:=make([]mskClusterInfo,0)
	seen:=map[string]bool{}
	for {
		page,err:=client.ListClustersV2(ctx,input)
		if err!=nil{return nil,fmt.Errorf("list clusters: %w",err)}
		for _,cluster:=range page.ClusterInfoList{
			info:=mskClusterInfo{Name:aws.ToString(cluster.ClusterName),ARN:aws.ToString(cluster.ClusterArn),State:aws.ToString(cluster.State),Type:string(cluster.ClusterType)}
			if cluster.Provisioned!=nil{
				if cluster.Provisioned.CurrentBrokerSoftwareInfo!=nil{info.KafkaVersion=aws.ToString(cluster.Provisioned.CurrentBrokerSoftwareInfo.KafkaVersion)}
				info.BrokerCount=aws.ToInt32(cluster.Provisioned.NumberOfBrokerNodes)
			}
			items=append(items,info)
		}
		token:=aws.ToString(page.NextToken)
		if token==""{break}
		if seen[token]{return nil,fmt.Errorf("MSK pagination returned a repeated next token")}
		seen[token]=true
		input.NextToken=aws.String(token)
	}
	return items,nil
}

func describeMSKCluster(ctx context.Context,client mskDescribeAPI,arn string)(mskClusterInfo,error){
	result,err:=client.DescribeClusterV2(ctx,&kafka.DescribeClusterV2Input{ClusterArn:aws.String(arn)})
	if err!=nil{return mskClusterInfo{},fmt.Errorf("describe cluster: %w",err)}
	if result==nil||result.ClusterInfo==nil{return mskClusterInfo{},fmt.Errorf("MSK cluster %q was not returned",arn)}
	cluster:=result.ClusterInfo
	info:=mskClusterInfo{Name:aws.ToString(cluster.ClusterName),ARN:aws.ToString(cluster.ClusterArn),State:aws.ToString(cluster.State),Type:string(cluster.ClusterType)}
	if cluster.Provisioned==nil{return info,nil}
	p:=cluster.Provisioned
	info.BrokerCount=aws.ToInt32(p.NumberOfBrokerNodes)
	if p.CurrentBrokerSoftwareInfo!=nil{info.KafkaVersion=aws.ToString(p.CurrentBrokerSoftwareInfo.KafkaVersion)}
	if p.BrokerNodeGroupInfo!=nil{
		info.BrokerInstanceType=aws.ToString(p.BrokerNodeGroupInfo.InstanceType)
		for _,subnet:=range p.BrokerNodeGroupInfo.ClientSubnets{if subnet!=""{info.Subnets=append(info.Subnets,subnet)}}
		if p.BrokerNodeGroupInfo.StorageInfo!=nil&&p.BrokerNodeGroupInfo.StorageInfo.EbsStorageInfo!=nil{info.BrokerStorageGiB=aws.ToInt32(p.BrokerNodeGroupInfo.StorageInfo.EbsStorageInfo.VolumeSize)}
	}
	if p.ClientAuthentication!=nil{
		auth:=p.ClientAuthentication
		if auth.Sasl!=nil{
			if auth.Sasl.Iam!=nil&&aws.ToBool(auth.Sasl.Iam.Enabled){info.Authentication=append(info.Authentication,"SASL/IAM")}
			if auth.Sasl.Scram!=nil&&aws.ToBool(auth.Sasl.Scram.Enabled){info.Authentication=append(info.Authentication,"SASL/SCRAM")}
		}
		if auth.Tls!=nil&&aws.ToBool(auth.Tls.Enabled){info.Authentication=append(info.Authentication,"TLS/mTLS")}
		if auth.Unauthenticated!=nil&&aws.ToBool(auth.Unauthenticated.Enabled){info.Authentication=append(info.Authentication,"Unauthenticated")}
	}
	if p.EncryptionInfo!=nil{
		if p.EncryptionInfo.EncryptionAtRest!=nil{
			info.EncryptionAtRest=true
			info.KMSKeyARN=aws.ToString(p.EncryptionInfo.EncryptionAtRest.DataVolumeKMSKeyId)
		}
		if p.EncryptionInfo.EncryptionInTransit!=nil{
			info.ClientBrokerEncryption=string(p.EncryptionInfo.EncryptionInTransit.ClientBroker)
			info.InClusterEncryption=aws.ToBool(p.EncryptionInfo.EncryptionInTransit.InCluster)
		}
	}
	info.EnhancedMonitoring=string(p.EnhancedMonitoring)
	info.StorageMode=string(p.StorageMode)
	return info,nil
}

func renderMSKClusters(cmd *cobra.Command,format string,items []mskClusterInfo)error{
	if format=="json"{return output.JSON(cmd.OutOrStdout(),items)}
	rows:=make([][]string,0,len(items))
	for _,item:=range items{rows=append(rows,[]string{item.Name,item.State,item.Type,item.KafkaVersion,fmt.Sprintf("%d",item.BrokerCount),item.ARN})}
	return output.Table(cmd.OutOrStdout(),[]string{"NAME","STATE","TYPE","KAFKA","BROKERS","ARN"},rows)
}

func renderMSKCluster(cmd *cobra.Command,format string,info mskClusterInfo)error{
	if format=="json"{return output.JSON(cmd.OutOrStdout(),info)}
	rows:=[][]string{
		{"Name",info.Name},{"ARN",info.ARN},{"State",info.State},{"Type",info.Type},
		{"Kafka version",info.KafkaVersion},{"Broker count",fmt.Sprintf("%d",info.BrokerCount)},
		{"Broker instance type",info.BrokerInstanceType},{"Broker storage",fmt.Sprintf("%d GiB",info.BrokerStorageGiB)},
		{"Authentication",joinValues(info.Authentication)},{"Encryption at rest",yesNo(info.EncryptionAtRest)},
		{"KMS key",info.KMSKeyARN},{"Client-broker encryption",info.ClientBrokerEncryption},
		{"In-cluster encryption",yesNo(info.InClusterEncryption)},{"Enhanced monitoring",info.EnhancedMonitoring},
		{"Storage mode",info.StorageMode},{"Client subnets",joinValues(info.Subnets)},
	}
	return output.Table(cmd.OutOrStdout(),[]string{"SETTING","VALUE"},rows)
}

func joinValues(values []string)string{
	if len(values)==0{return "not configured"}
	result:=""
	for i,value:=range values{if i>0{result+=", "};result+=value}
	return result
}

var _ = types.ClusterTypeProvisioned
