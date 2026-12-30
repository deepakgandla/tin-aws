package cli

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafka"
	"github.com/aws/aws-sdk-go-v2/service/kafka/types"
)

type fakeMSKList struct { pages []*kafka.ListClustersV2Output; inputs []*kafka.ListClustersV2Input; calls int }
func(f *fakeMSKList)ListClustersV2(_ context.Context,in *kafka.ListClustersV2Input,_ ...func(*kafka.Options))(*kafka.ListClustersV2Output,error){
	copy:=*in;f.inputs=append(f.inputs,&copy);page:=f.pages[f.calls];f.calls++;return page,nil
}
type fakeMSKDescribe struct { out *kafka.DescribeClusterV2Output; input *kafka.DescribeClusterV2Input }
func(f *fakeMSKDescribe)DescribeClusterV2(_ context.Context,in *kafka.DescribeClusterV2Input,_ ...func(*kafka.Options))(*kafka.DescribeClusterV2Output,error){f.input=in;return f.out,nil}

func TestListMSKClustersPaginatesAndMapsProvisioned(t *testing.T){
	client:=&fakeMSKList{pages:[]*kafka.ListClustersV2Output{
		{ClusterInfoList:[]types.Cluster{{ClusterName:aws.String("orders"),ClusterArn:aws.String("arn:orders"),ClusterType:types.ClusterTypeProvisioned,State:types.ClusterStateActive,Provisioned:&types.Provisioned{NumberOfBrokerNodes:aws.Int32(3),CurrentBrokerSoftwareInfo:&types.BrokerSoftwareInfo{KafkaVersion:aws.String("3.6.0")}}}},NextToken:aws.String("next")},
		{ClusterInfoList:[]types.Cluster{{ClusterName:aws.String("events"),ClusterArn:aws.String("arn:events"),ClusterType:types.ClusterTypeServerless,State:types.ClusterStateActive}}},
	}}
	got,err:=listMSKClusters(context.Background(),client,"ord");if err!=nil{t.Fatal(err)}
	if len(got)!=2||got[0].Name!="orders"||got[0].BrokerCount!=3||got[0].KafkaVersion!="3.6.0"||got[1].Type!="SERVERLESS"{t.Fatalf("unexpected clusters: %+v",got)}
	if client.inputs[0].ClusterNameFilter==nil||aws.ToString(client.inputs[0].ClusterNameFilter)!="ord"||aws.ToString(client.inputs[1].NextToken)!="next"{t.Fatalf("unexpected pagination inputs: %+v",client.inputs)}
}

func TestListMSKClustersRejectsRepeatedToken(t *testing.T){
	client:=&fakeMSKList{pages:[]*kafka.ListClustersV2Output{{NextToken:aws.String("again")},{NextToken:aws.String("again")}}}
	if _,err:=listMSKClusters(context.Background(),client,"");err==nil{t.Fatal("expected repeated token error")}
}

func TestDescribeMSKClusterMapsConfiguration(t *testing.T){
	client:=&fakeMSKDescribe{out:&kafka.DescribeClusterV2Output{ClusterInfo:&types.Cluster{
		ClusterName:aws.String("orders"),ClusterArn:aws.String("arn:orders"),ClusterType:types.ClusterTypeProvisioned,State:types.ClusterStateActive,
		Provisioned:&types.Provisioned{
			NumberOfBrokerNodes:aws.Int32(6),
			CurrentBrokerSoftwareInfo:&types.BrokerSoftwareInfo{KafkaVersion:aws.String("3.6.0")},
			BrokerNodeGroupInfo:&types.BrokerNodeGroupInfo{InstanceType:aws.String("kafka.m5.4xlarge"),ClientSubnets:[]string{"subnet-a","subnet-b"},StorageInfo:&types.StorageInfo{EbsStorageInfo:&types.EBSStorageInfo{VolumeSize:aws.Int32(1000)}}},
			ClientAuthentication:&types.ClientAuthentication{Sasl:&types.Sasl{Iam:&types.Iam{Enabled:aws.Bool(true)},Scram:&types.Scram{Enabled:aws.Bool(true)}},Tls:&types.Tls{Enabled:aws.Bool(true)}},
			EncryptionInfo:&types.EncryptionInfo{EncryptionAtRest:&types.EncryptionAtRest{DataVolumeKMSKeyId:aws.String("arn:kms:key")},EncryptionInTransit:&types.EncryptionInTransit{ClientBroker:types.ClientBrokerTls,InCluster:aws.Bool(true)}},
			EnhancedMonitoring:types.EnhancedMonitoringPerTopicPerBroker,StorageMode:types.StorageModeTiered,
		},
	}}}
	got,err:=describeMSKCluster(context.Background(),client,"arn:orders");if err!=nil{t.Fatal(err)}
	if aws.ToString(client.input.ClusterArn)!="arn:orders"||got.BrokerCount!=6||got.KafkaVersion!="3.6.0"||got.BrokerInstanceType!="kafka.m5.4xlarge"||got.BrokerStorageGiB!=1000{t.Fatalf("unexpected cluster details: %+v",got)}
	if len(got.Authentication)!=3||!got.EncryptionAtRest||got.KMSKeyARN!="arn:kms:key"||got.ClientBrokerEncryption!="TLS"||!got.InClusterEncryption||len(got.Subnets)!=2{t.Fatalf("unexpected security details: %+v",got)}
}
