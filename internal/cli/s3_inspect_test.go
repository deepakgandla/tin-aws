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

type fakeS3HeadObjectClient struct{out *s3.HeadObjectOutput;err error;input *s3.HeadObjectInput}
func(f *fakeS3HeadObjectClient)HeadObject(_ context.Context,in *s3.HeadObjectInput,_ ...func(*s3.Options))(*s3.HeadObjectOutput,error){f.input=in;return f.out,f.err}

func TestInspectS3ObjectMapsMetadata(t *testing.T){
	modified:=time.Date(2026,time.December,30,10,0,0,0,time.UTC)
	client:=&fakeS3HeadObjectClient{out:&s3.HeadObjectOutput{ContentLength:aws.Int64(321),ContentType:aws.String("application/json"),ETag:aws.String("\"etag\""),LastModified:&modified,StorageClass:"STANDARD",ServerSideEncryption:types.ServerSideEncryptionAwsKms,SSEKMSKeyId:aws.String("kms-1"),VersionId:aws.String("version-1"),Metadata:map[string]string{"owner":"platform"}}}
	got,err:=inspectS3Object(context.Background(),client,"logs-bucket","app/log.json");if err!=nil{t.Fatal(err)}
	if aws.ToString(client.input.Bucket)!="logs-bucket"||aws.ToString(client.input.Key)!="app/log.json"{t.Fatalf("wrong HeadObject input: %+v",client.input)}
	if got.Size!=321||got.ContentType!="application/json"||got.Encryption!="aws:kms"||got.KMSKeyID!="kms-1"||got.VersionID!="version-1"||got.Metadata["owner"]!="platform"{t.Fatalf("unexpected object info: %+v",got)}
}
func TestInspectS3ObjectReturnsAPIError(t *testing.T){want:=errors.New("denied");_,err:=inspectS3Object(context.Background(),&fakeS3HeadObjectClient{err:want},"bucket","key");if !errors.Is(err,want){t.Fatalf("error=%v",err)}}
