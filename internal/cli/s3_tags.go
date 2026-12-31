package cli

import (
	"context"
	"fmt"
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type s3GetObjectTaggingAPI interface {
	GetObjectTagging(context.Context, *s3.GetObjectTaggingInput, ...func(*s3.Options)) (*s3.GetObjectTaggingOutput, error)
}

type s3ObjectTag struct {
	Key string `json:"key"`
	Value string `json:"value"`
}

func newS3TagsCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{
		Use: "tags BUCKET KEY",
		Short: "Inspect tags attached to an S3 object",
		Long: "Reads object tags without retrieving object content. Requires s3:GetObjectTagging for the specified object.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil { return err }
			if cfg.Region == "" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
			items, err := getS3ObjectTags(cmd.Context(), s3.NewFromConfig(cfg), args[0], args[1])
			if err != nil { return apperr.Wrap("get S3 object tags", err) }
			if settings.Output == "json" { return output.JSON(cmd.OutOrStdout(), items) }
			rows := make([][]string, 0, len(items))
			for _, item := range items { rows = append(rows, []string{item.Key, item.Value}) }
			return output.Table(cmd.OutOrStdout(), []string{"TAG", "VALUE"}, rows)
		},
	}
}

func getS3ObjectTags(ctx context.Context, client s3GetObjectTaggingAPI, bucket, key string) ([]s3ObjectTag, error) {
	result, err := client.GetObjectTagging(ctx, &s3.GetObjectTaggingInput{Bucket: aws.String(bucket), Key: aws.String(key)})
	if err != nil { return nil, fmt.Errorf("get object tagging: %w", err) }
	items := make([]s3ObjectTag, 0, len(result.TagSet))
	for _, tag := range result.TagSet { items = append(items, s3ObjectTag{Key: aws.ToString(tag.Key), Value: aws.ToString(tag.Value)}) }
	sort.Slice(items, func(i, j int) bool { return items[i].Key < items[j].Key })
	return items, nil
}
