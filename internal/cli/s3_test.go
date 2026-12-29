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

type fakeS3Client struct {
	pages []*s3.ListBucketsOutput
	err   error
	calls int
	tokens []string
}

func (f *fakeS3Client) ListBuckets(_ context.Context, input *s3.ListBucketsInput, _ ...func(*s3.Options)) (*s3.ListBucketsOutput, error) {
	f.calls++
	f.tokens = append(f.tokens, aws.ToString(input.ContinuationToken))
	if f.err != nil {
		return nil, f.err
	}
	return f.pages[f.calls-1], nil
}

func TestListS3BucketsPaginatesAndMapsFields(t *testing.T) {
	created := time.Date(2026, time.December, 1, 2, 3, 4, 0, time.UTC)
	client := &fakeS3Client{pages: []*s3.ListBucketsOutput{
		{
			Buckets: []types.Bucket{{
				Name: aws.String("logs-prod"), BucketRegion: aws.String("ap-south-1"), CreationDate: &created,
			}},
			ContinuationToken: aws.String("page-2"),
		},
		{
			Buckets: []types.Bucket{{Name: aws.String("archive"), BucketRegion: aws.String("eu-west-1")}},
		},
	}}

	got, err := listS3Buckets(context.Background(), client)
	if err != nil {
		t.Fatalf("listS3Buckets() error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d buckets, want 2", len(got))
	}
	if got[0].Name != "logs-prod" || got[0].Region != "ap-south-1" || got[0].CreationDate == nil {
		t.Fatalf("unexpected first bucket: %+v", got[0])
	}
	if got[1].Name != "archive" || got[1].Region != "eu-west-1" {
		t.Fatalf("unexpected second bucket: %+v", got[1])
	}
	if client.calls != 2 || len(client.tokens) != 2 || client.tokens[1] != "page-2" {
		t.Fatalf("pagination not followed: calls=%d tokens=%v", client.calls, client.tokens)
	}
}

func TestListS3BucketsReturnsAPIError(t *testing.T) {
	wantErr := errors.New("access denied")
	client := &fakeS3Client{err: wantErr}
	if _, err := listS3Buckets(context.Background(), client); !errors.Is(err, wantErr) {
		t.Fatalf("listS3Buckets() error = %v, want wrapped access denied", err)
	}
}
