package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type s3ListObjectsAPI interface {
	ListObjectsV2(context.Context,*s3.ListObjectsV2Input,...func(*s3.Options))(*s3.ListObjectsV2Output,error)
}

type s3ObjectInfo struct {
	Key string `json:"key"`
	Size int64 `json:"size_bytes"`
	LastModified *time.Time `json:"last_modified,omitempty"`
	ETag string `json:"etag,omitempty"`
	StorageClass string `json:"storage_class,omitempty"`
}

func newS3ObjectsCommand(settings *config.Config)*cobra.Command{
	var prefix string
	cmd:=&cobra.Command{Use:"objects BUCKET",Short:"List objects in an S3 bucket",Long:"Lists object keys and metadata under an optional prefix. In an interactive terminal, browse prefixes and preview up to 64 KiB of supported text objects using a ranged read; no object is saved locally. Requires s3:ListBucket and s3:GetObject for previews.",Args:cobra.ExactArgs(1),RunE:func(cmd *cobra.Command,args []string)error{
		cfg,err:=loadAWSConfig(cmd.Context(),*settings);if err!=nil{return err}
		if cfg.Region==""{return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")}
		client := s3.NewFromConfig(cfg)
		if settings.Output != "json" && isInteractiveTerminal() {
			program := tea.NewProgram(newS3ObjectBrowserModel(cmd.Context(), client, args[0], prefix), tea.WithAltScreen(), tea.WithInput(cmd.InOrStdin()), tea.WithOutput(cmd.OutOrStdout()))
			_, err := program.Run()
			return err
		}
		items,err:=listS3Objects(cmd.Context(),client,args[0],prefix);if err!=nil{return apperr.Wrap("list S3 objects",err)}
		return renderS3Objects(cmd,settings.Output,items)
	}}
	cmd.Flags().StringVar(&prefix,"prefix","","Only list keys beginning with this prefix")
	return cmd
}

func listS3Objects(ctx context.Context,client s3ListObjectsAPI,bucket,prefix string)([]s3ObjectInfo,error){
	input:=&s3.ListObjectsV2Input{Bucket:aws.String(bucket),Prefix:aws.String(prefix),MaxKeys:aws.Int32(1000)}
	items:=make([]s3ObjectInfo,0)
	for{page,err:=client.ListObjectsV2(ctx,input);if err!=nil{return nil,fmt.Errorf("list objects: %w",err)}
		for _,obj:=range page.Contents{items=append(items,s3ObjectInfo{Key:aws.ToString(obj.Key),Size:aws.ToInt64(obj.Size),LastModified:obj.LastModified,ETag:aws.ToString(obj.ETag),StorageClass:string(obj.StorageClass)})}
		if !aws.ToBool(page.IsTruncated)||page.NextContinuationToken==nil||aws.ToString(page.NextContinuationToken)==""{break}
		input.ContinuationToken=page.NextContinuationToken
	}
	return items,nil
}

func renderS3Objects(cmd *cobra.Command,format string,items []s3ObjectInfo)error{
	if format=="json"{return output.JSON(cmd.OutOrStdout(),items)}
	rows:=make([][]string,0,len(items));for _,v:=range items{modified:="";if v.LastModified!=nil{modified=v.LastModified.Format(time.RFC3339)};rows=append(rows,[]string{v.Key,fmt.Sprint(v.Size),v.StorageClass,modified,v.ETag})}
	return output.Table(cmd.OutOrStdout(),[]string{"KEY","SIZE BYTES","STORAGE CLASS","LAST MODIFIED","ETAG"},rows)
}

