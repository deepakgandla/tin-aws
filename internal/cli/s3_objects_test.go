package cli

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type fakeS3ObjectsClient struct{pages []*s3.ListObjectsV2Output;err error;calls int;inputs []*s3.ListObjectsV2Input}
func(f *fakeS3ObjectsClient)ListObjectsV2(_ context.Context,in *s3.ListObjectsV2Input,_ ...func(*s3.Options))(*s3.ListObjectsV2Output,error){f.calls++;f.inputs=append(f.inputs,in);if f.err!=nil{return nil,f.err};return f.pages[f.calls-1],nil}

func TestListS3ObjectsPaginatesAndMaps(t *testing.T){
	now:=time.Date(2026,time.December,2,3,4,5,0,time.UTC)
	client:=&fakeS3ObjectsClient{pages:[]*s3.ListObjectsV2Output{
		{Contents:[]types.Object{{Key:aws.String("logs/a.json"),Size:aws.Int64(123),LastModified:&now,ETag:aws.String("\"abc\""),StorageClass:types.ObjectStorageClassStandard}},IsTruncated:aws.Bool(true),NextContinuationToken:aws.String("next")},
		{Contents:[]types.Object{{Key:aws.String("logs/b.json"),Size:aws.Int64(456)}},IsTruncated:aws.Bool(false)},
	}}
	got,err:=listS3Objects(context.Background(),client,"logs-bucket","logs/");if err!=nil{t.Fatal(err)}
	if len(got)!=2||got[0].Key!="logs/a.json"||got[0].Size!=123||got[0].StorageClass!="STANDARD"||got[1].Key!="logs/b.json"{t.Fatalf("unexpected objects: %+v",got)}
	if client.calls!=2||aws.ToString(client.inputs[0].Prefix)!="logs/"||aws.ToString(client.inputs[1].ContinuationToken)!="next"{t.Fatalf("pagination or prefix incorrect: %+v",client.inputs)}
}
func TestListS3ObjectsReturnsAPIError(t *testing.T){want:=errors.New("denied");_,err:=listS3Objects(context.Background(),&fakeS3ObjectsClient{err:want},"bucket","");if !errors.Is(err,want){t.Fatalf("error=%v",err)}}
