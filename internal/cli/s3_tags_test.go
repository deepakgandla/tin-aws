package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type fakeS3ObjectTags struct { out *s3.GetObjectTaggingOutput; err error }
func (f *fakeS3ObjectTags) GetObjectTagging(context.Context,*s3.GetObjectTaggingInput,...func(*s3.Options))(*s3.GetObjectTaggingOutput,error){ return f.out,f.err }

func TestGetS3ObjectTagsSortsTags(t *testing.T) {
	client:=&fakeS3ObjectTags{out:&s3.GetObjectTaggingOutput{TagSet:[]types.Tag{{Key:aws.String("z"),Value:aws.String("last")},{Key:aws.String("a"),Value:aws.String("first")}}}}
	got,err:=getS3ObjectTags(context.Background(),client,"bucket","key")
	if err!=nil { t.Fatal(err) }
	if len(got)!=2 || got[0].Key!="a" || got[1].Key!="z" { t.Fatalf("tags not sorted: %#v",got) }
}

func TestGetS3ObjectTagsPropagatesError(t *testing.T) {
	client:=&fakeS3ObjectTags{err:errors.New("denied")}
	if _,err:=getS3ObjectTags(context.Background(),client,"bucket","key"); err==nil { t.Fatal("expected error") }
}
