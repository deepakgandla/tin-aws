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

type fakeS3Versions struct { pages []*s3.ListObjectVersionsOutput; err error; calls int }
func (f *fakeS3Versions) ListObjectVersions(_ context.Context, _ *s3.ListObjectVersionsInput, _ ...func(*s3.Options)) (*s3.ListObjectVersionsOutput,error) {
	if f.err!=nil { return nil,f.err }
	page:=f.pages[f.calls]; f.calls++; return page,nil
}

func TestListS3ObjectVersionsMapsVersionsAndDeleteMarkers(t *testing.T) {
	now:=time.Date(2026,12,31,0,0,0,0,time.UTC)
	client:=&fakeS3Versions{pages:[]*s3.ListObjectVersionsOutput{
		{IsTruncated:aws.Bool(true),NextKeyMarker:aws.String("file.txt"),NextVersionIdMarker:aws.String("v1"),Versions:[]types.ObjectVersion{{Key:aws.String("file.txt"),VersionId:aws.String("v1"),IsLatest:aws.Bool(true),Size:aws.Int64(12),LastModified:&now}},DeleteMarkers:[]types.DeleteMarkerEntry{{Key:aws.String("file.txt"),VersionId:aws.String("v0"),IsLatest:aws.Bool(false)}}},
		{IsTruncated:aws.Bool(false),Versions:[]types.ObjectVersion{{Key:aws.String("file.txt"),VersionId:aws.String("v2"),Size:aws.Int64(8)},{Key:aws.String("file.txt-other"),VersionId:aws.String("skip")}}},
	}}
	got,err:=listS3ObjectVersions(context.Background(),client,"bucket","file.txt")
	if err!=nil { t.Fatal(err) }
	if len(got)!=3 || !got[0].IsLatest || !got[1].IsDeleteMarker || client.calls!=2 { t.Fatalf("unexpected result: %#v calls=%d",got,client.calls) }
}

func TestListS3ObjectVersionsPropagatesError(t *testing.T) {
	client:=&fakeS3Versions{err:errors.New("denied")}
	if _,err:=listS3ObjectVersions(context.Background(),client,"bucket","file.txt"); err==nil { t.Fatal("expected error") }
}
