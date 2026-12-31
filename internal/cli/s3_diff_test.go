package cli

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type fakeS3VersionDiff struct { bodies map[string]string; calls []*s3.GetObjectInput; err error }
func (f *fakeS3VersionDiff) GetObject(_ context.Context,in *s3.GetObjectInput,_ ...func(*s3.Options))(*s3.GetObjectOutput,error){
	f.calls=append(f.calls,in)
	if f.err!=nil{return nil,f.err}
	body,ok:=f.bodies[aws.ToString(in.VersionId)]
	if !ok{return nil,errors.New("missing version")}
	return &s3.GetObjectOutput{Body:io.NopCloser(strings.NewReader(body)),ContentLength:aws.Int64(int64(len(body)))},nil
}

func TestDiffTextLinesReportsAddsAndRemoves(t *testing.T){
	got:=diffTextLines([]string{"one","two","three"},[]string{"one","changed","three","four"})
	if len(got)!=3 {t.Fatalf("got %d changes: %#v",len(got),got)}
	if got[0].Kind!="removed" || got[0].Text!="two" {t.Fatalf("first change: %#v",got[0])}
	if got[1].Kind!="added" || got[1].Text!="changed" {t.Fatalf("second change: %#v",got[1])}
	if got[2].Kind!="added" || got[2].Text!="four" {t.Fatalf("third change: %#v",got[2])}
}

func TestCompareS3VersionsUsesVersionedRangedReads(t *testing.T){
	client:=&fakeS3VersionDiff{bodies:map[string]string{"v1":"alpha\nbeta\n","v2":"alpha\ngamma\n"}}
	got,err:=compareS3Versions(context.Background(),client,"bucket","file.txt","v1","v2")
	if err!=nil{t.Fatal(err)}
	if len(got.Changes)!=2 || got.Changes[0].Kind!="removed" || got.Changes[1].Kind!="added"{t.Fatalf("unexpected diff: %#v",got.Changes)}
	if len(client.calls)!=2 {t.Fatalf("expected 2 reads, got %d",len(client.calls))}
	for _,call:=range client.calls {if aws.ToString(call.Range)!="bytes=0-262143" {t.Fatalf("range = %q",aws.ToString(call.Range))}}
}

func TestCompareS3VersionsRejectsBinaryContent(t *testing.T){
	client:=&fakeS3VersionDiff{bodies:map[string]string{"v1":"text","v2":"\x00binary"}}
	if _,err:=compareS3Versions(context.Background(),client,"bucket","file","v1","v2");err==nil{t.Fatal("expected binary content error")}
}

func TestCompareS3VersionsPropagatesReadError(t *testing.T){
	client:=&fakeS3VersionDiff{err:errors.New("access denied")}
	if _,err:=compareS3Versions(context.Background(),client,"bucket","file","v1","v2");err==nil{t.Fatal("expected error")}
}
