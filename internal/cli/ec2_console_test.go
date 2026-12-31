package cli

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
)

type fakeEC2ConsoleOutput struct { out *ec2.GetConsoleOutputOutput; err error; input *ec2.GetConsoleOutputInput }
func (f *fakeEC2ConsoleOutput) GetConsoleOutput(_ context.Context, in *ec2.GetConsoleOutputInput, _ ...func(*ec2.Options)) (*ec2.GetConsoleOutputOutput,error) { f.input=in; return f.out,f.err }

func TestGetEC2ConsoleOutputDecodesBase64(t *testing.T) {
	encoded:=base64.StdEncoding.EncodeToString([]byte("boot complete"))
	stamp:=time.Date(2026,12,31,1,2,3,0,time.UTC)
	client:=&fakeEC2ConsoleOutput{out:&ec2.GetConsoleOutputOutput{Output:aws.String(encoded),Timestamp:&stamp}}
	got,err:=getEC2ConsoleOutput(context.Background(),client,"i-123",true)
	if err!=nil { t.Fatal(err) }
	if got.Output!="boot complete" || !got.Available { t.Fatalf("unexpected output: %#v",got) }
	if client.input==nil || !aws.ToBool(client.input.Latest) { t.Fatal("expected latest flag to be passed") }
}

func TestGetEC2ConsoleOutputPropagatesError(t *testing.T) {
	client:=&fakeEC2ConsoleOutput{err:errors.New("denied")}
	if _,err:=getEC2ConsoleOutput(context.Background(),client,"i-123",false); err==nil { t.Fatal("expected error") }
}
