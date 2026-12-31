package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type s3ListObjectVersionsAPI interface {
	ListObjectVersions(context.Context, *s3.ListObjectVersionsInput, ...func(*s3.Options)) (*s3.ListObjectVersionsOutput, error)
}

type s3ObjectVersionInfo struct {
	VersionID string `json:"version_id"`
	IsLatest bool `json:"is_latest"`
	IsDeleteMarker bool `json:"is_delete_marker"`
	Size int64 `json:"size_bytes,omitempty"`
	LastModified *time.Time `json:"last_modified,omitempty"`
	ETag string `json:"etag,omitempty"`
	StorageClass string `json:"storage_class,omitempty"`
}

func newS3VersionsCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{
		Use: "versions BUCKET KEY",
		Short: "List version history and delete markers for an S3 object",
		Long: "Lists all versions and delete markers for the exact object key. Requires s3:ListBucketVersions on the bucket.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil { return err }
			if cfg.Region == "" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
			items, err := listS3ObjectVersions(cmd.Context(), s3.NewFromConfig(cfg), args[0], args[1])
			if err != nil { return apperr.Wrap("list S3 object versions", err) }
			return renderS3ObjectVersions(cmd, settings.Output, items)
		},
	}
}

func listS3ObjectVersions(ctx context.Context, client s3ListObjectVersionsAPI, bucket, key string) ([]s3ObjectVersionInfo, error) {
	input := &s3.ListObjectVersionsInput{Bucket: aws.String(bucket), Prefix: aws.String(key), MaxKeys: aws.Int32(1000)}
	items := make([]s3ObjectVersionInfo, 0)
	seen := make(map[string]struct{})
	for {
		page, err := client.ListObjectVersions(ctx, input)
		if err != nil { return nil, fmt.Errorf("list object versions: %w", err) }
		for _, v := range page.Versions {
			if aws.ToString(v.Key) != key { continue }
			items = append(items, s3ObjectVersionInfo{VersionID: aws.ToString(v.VersionId), IsLatest: aws.ToBool(v.IsLatest), Size: aws.ToInt64(v.Size), LastModified: v.LastModified, ETag: aws.ToString(v.ETag), StorageClass: string(v.StorageClass)})
		}
		for _, v := range page.DeleteMarkers {
			if aws.ToString(v.Key) != key { continue }
			items = append(items, s3ObjectVersionInfo{VersionID: aws.ToString(v.VersionId), IsLatest: aws.ToBool(v.IsLatest), IsDeleteMarker: true, LastModified: v.LastModified})
		}
		if !aws.ToBool(page.IsTruncated) || page.NextKeyMarker == nil || aws.ToString(page.NextKeyMarker) == "" { break }
		token := aws.ToString(page.NextKeyMarker) + "|" + aws.ToString(page.NextVersionIdMarker)
		if _, ok := seen[token]; ok { return nil, fmt.Errorf("S3 repeated version marker while listing %q", key) }
		seen[token] = struct{}{}
		input.KeyMarker = page.NextKeyMarker
		input.VersionIdMarker = page.NextVersionIdMarker
	}
	return items, nil
}

func renderS3ObjectVersions(cmd *cobra.Command, format string, items []s3ObjectVersionInfo) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), items) }
	rows := make([][]string, 0, len(items))
	for _, v := range items {
		modified := ""
		if v.LastModified != nil { modified = v.LastModified.Format(time.RFC3339) }
		kind := "version"
		if v.IsDeleteMarker { kind = "delete-marker" }
		latest := ""
		if v.IsLatest { latest = "yes" }
		rows = append(rows, []string{v.VersionID, kind, latest, fmt.Sprint(v.Size), v.StorageClass, modified, v.ETag})
	}
	return output.Table(cmd.OutOrStdout(), []string{"VERSION ID", "TYPE", "LATEST", "SIZE BYTES", "STORAGE CLASS", "LAST MODIFIED", "ETAG"}, rows)
}
