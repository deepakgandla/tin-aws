package cli

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type s3HeadObjectAPI interface {
	HeadObject(context.Context,*s3.HeadObjectInput,...func(*s3.Options))(*s3.HeadObjectOutput,error)
}

type s3ObjectInspection struct {
	Bucket string `json:"bucket"`
	Key string `json:"key"`
	Size int64 `json:"size_bytes"`
	ContentType string `json:"content_type,omitempty"`
	ETag string `json:"etag,omitempty"`
	LastModified *time.Time `json:"last_modified,omitempty"`
	StorageClass string `json:"storage_class,omitempty"`
	Encryption string `json:"encryption,omitempty"`
	KMSKeyID string `json:"kms_key_id,omitempty"`
	VersionID string `json:"version_id,omitempty"`
	CacheControl string `json:"cache_control,omitempty"`
	ContentEncoding string `json:"content_encoding,omitempty"`
	ContentDisposition string `json:"content_disposition,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

func newS3InspectObjectCommand(settings *config.Config)*cobra.Command{
	return &cobra.Command{Use:"inspect BUCKET KEY",Short:"Inspect S3 object metadata without downloading the object",Long:"Reads object headers and user metadata using HeadObject. Requires s3:GetObject for the specified object. Does not retrieve object contents.",Args:cobra.ExactArgs(2),RunE:func(cmd *cobra.Command,args []string)error{
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err}
		if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		info,err:=inspectS3Object(cmd.Context(),s3.NewFromConfig(cfg),args[0],args[1]);if err!=nil{return apperr.Wrap("inspect S3 object",err)}
		return renderS3ObjectInspection(cmd,settings.Output,info)
	}}
}

func inspectS3Object(ctx context.Context,client s3HeadObjectAPI,bucket,key string)(s3ObjectInspection,error){
	result,err:=client.HeadObject(ctx,&s3.HeadObjectInput{Bucket:aws.String(bucket),Key:aws.String(key)})
	if err!=nil{return s3ObjectInspection{},fmt.Errorf("head object: %w",err)}
	return s3ObjectInspection{Bucket:bucket,Key:key,Size:aws.ToInt64(result.ContentLength),ContentType:aws.ToString(result.ContentType),ETag:aws.ToString(result.ETag),LastModified:result.LastModified,StorageClass:string(result.StorageClass),Encryption:string(result.ServerSideEncryption),KMSKeyID:aws.ToString(result.SSEKMSKeyId),VersionID:aws.ToString(result.VersionId),CacheControl:aws.ToString(result.CacheControl),ContentEncoding:aws.ToString(result.ContentEncoding),ContentDisposition:aws.ToString(result.ContentDisposition),Metadata:result.Metadata},nil
}

func renderS3ObjectInspection(cmd *cobra.Command,format string,v s3ObjectInspection)error{
	if format=="json"{return output.JSON(cmd.OutOrStdout(),v)}
	rows:=[][]string{{"Bucket",v.Bucket},{"Key",v.Key},{"Size bytes",fmt.Sprint(v.Size)},{"Content type",v.ContentType},{"ETag",v.ETag},{"Storage class",v.StorageClass},{"Encryption",v.Encryption},{"KMS key",v.KMSKeyID},{"Version ID",v.VersionID},{"Cache control",v.CacheControl},{"Content encoding",v.ContentEncoding},{"Content disposition",v.ContentDisposition}}
	if v.LastModified!=nil{rows=append(rows,[]string{"Last modified",v.LastModified.Format(time.RFC3339)})}
	if err:=output.Table(cmd.OutOrStdout(),[]string{"PROPERTY","VALUE"},rows);err!=nil{return err}
	if len(v.Metadata)==0{return nil}
	keys:=make([]string,0,len(v.Metadata));for key:=range v.Metadata{keys=append(keys,key)};sort.Strings(keys)
	metadataRows:=make([][]string,0,len(keys));for _,key:=range keys{metadataRows=append(metadataRows,[]string{key,v.Metadata[key]})}
	if _,err:=fmt.Fprintln(cmd.OutOrStdout(),"\nUser metadata");err!=nil{return err}
	return output.Table(cmd.OutOrStdout(),[]string{"KEY","VALUE"},metadataRows)
}
