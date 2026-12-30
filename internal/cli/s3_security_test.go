package cli

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type fakeS3SecurityClient struct{}
func(fakeS3SecurityClient)GetPublicAccessBlock(context.Context,*s3.GetPublicAccessBlockInput,...func(*s3.Options))(*s3.GetPublicAccessBlockOutput,error){return &s3.GetPublicAccessBlockOutput{PublicAccessBlockConfiguration:&types.PublicAccessBlockConfiguration{BlockPublicAcls:aws.Bool(true),IgnorePublicAcls:aws.Bool(true),BlockPublicPolicy:aws.Bool(true),RestrictPublicBuckets:aws.Bool(true)}},nil}
func(fakeS3SecurityClient)GetBucketPolicyStatus(context.Context,*s3.GetBucketPolicyStatusInput,...func(*s3.Options))(*s3.GetBucketPolicyStatusOutput,error){return &s3.GetBucketPolicyStatusOutput{PolicyStatus:&types.PolicyStatus{IsPublic:aws.Bool(false)}},nil}
func(fakeS3SecurityClient)GetBucketEncryption(context.Context,*s3.GetBucketEncryptionInput,...func(*s3.Options))(*s3.GetBucketEncryptionOutput,error){return &s3.GetBucketEncryptionOutput{ServerSideEncryptionConfiguration:&types.ServerSideEncryptionConfiguration{Rules:[]types.ServerSideEncryptionRule{{ApplyServerSideEncryptionByDefault:&types.ServerSideEncryptionByDefault{SSEAlgorithm:types.ServerSideEncryptionAes256}}}}},nil}
func(fakeS3SecurityClient)GetBucketVersioning(context.Context,*s3.GetBucketVersioningInput,...func(*s3.Options))(*s3.GetBucketVersioningOutput,error){return &s3.GetBucketVersioningOutput{Status:types.BucketVersioningStatusEnabled},nil}
func(fakeS3SecurityClient)GetBucketLogging(context.Context,*s3.GetBucketLoggingInput,...func(*s3.Options))(*s3.GetBucketLoggingOutput,error){return &s3.GetBucketLoggingOutput{LoggingEnabled:&types.LoggingEnabled{TargetBucket:aws.String("audit-logs")}},nil}

func TestInspectS3BucketSecurityReportsConfiguredControls(t *testing.T){
	got:=inspectS3BucketSecurity(context.Background(),fakeS3SecurityClient{},"app-data")
	if got.Bucket!="app-data"||got.PublicAccessBlock.Status!="enabled"||got.BucketPolicy.Status!="not_public"||got.DefaultEncryption.Status!="enabled"||got.Versioning.Status!="enabled"||got.ServerAccessLogging.Status!="enabled"{t.Fatalf("unexpected security report: %+v",got)}
	if len(got.Findings)!=0{t.Fatalf("unexpected findings: %v",got.Findings)}
}
