package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type s3ListBucketsAPI interface {
	ListBuckets(context.Context, *s3.ListBucketsInput, ...func(*s3.Options)) (*s3.ListBucketsOutput, error)
}

type s3BucketInfo struct {
	Name         string     `json:"name"`
	Region       string     `json:"region"`
	CreationDate *time.Time `json:"creation_date,omitempty"`
}

func newS3Command(settings *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "s3",
		Short: "Inspect Amazon S3 resources",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "buckets",
		Short: "Browse S3 buckets and inspect their configuration",
		Long:  "Browses buckets owned by the authenticated account. In an interactive terminal, use the arrow keys and Enter to inspect bucket configuration, or press o to browse the selected bucket's objects. Requires s3:ListAllMyBuckets.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil {
				return err
			}
			if cfg.Region == "" {
				return fmt.Errorf("AWS region is not configured; pass --region or configure a default region")
			}
			buckets, err := listS3Buckets(cmd.Context(), s3.NewFromConfig(cfg))
			if err != nil {
				return apperr.Wrap("list S3 buckets", err)
			}
			if settings.Output == "json" {
				return renderS3Buckets(cmd, settings.Output, buckets)
			}
			if isInteractiveTerminal() {
				program := tea.NewProgram(
					newS3BrowserModel(cmd.Context(), s3.NewFromConfig(cfg), buckets),
					tea.WithAltScreen(),
					tea.WithInput(cmd.InOrStdin()),
					tea.WithOutput(cmd.OutOrStdout()),
				)
				_, err := program.Run()
				return err
			}
			return renderS3Buckets(cmd, settings.Output, buckets)
		},
	})
	cmd.AddCommand(newS3ObjectsCommand(settings))
	cmd.AddCommand(newS3InspectObjectCommand(settings))
	cmd.AddCommand(newS3SecurityCommand(settings))
	cmd.AddCommand(newS3VersionsCommand(settings))
	cmd.AddCommand(newS3TagsCommand(settings))
	cmd.AddCommand(newS3DiffCommand(settings))
	return cmd
}

func listS3Buckets(ctx context.Context, client s3ListBucketsAPI) ([]s3BucketInfo, error) {
	input := &s3.ListBucketsInput{MaxBuckets: aws.Int32(1000)}
	buckets := make([]s3BucketInfo, 0)
	for {
		page, err := client.ListBuckets(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("list buckets: %w", err)
		}
		for _, bucket := range page.Buckets {
			buckets = append(buckets, s3BucketInfo{
				Name:         aws.ToString(bucket.Name),
				Region:       aws.ToString(bucket.BucketRegion),
				CreationDate: bucket.CreationDate,
			})
		}
		if page.ContinuationToken == nil || aws.ToString(page.ContinuationToken) == "" {
			break
		}
		input.ContinuationToken = page.ContinuationToken
	}
	return buckets, nil
}

func renderS3Buckets(cmd *cobra.Command, format string, buckets []s3BucketInfo) error {
	if format == "json" {
		return output.JSON(cmd.OutOrStdout(), buckets)
	}
	rows := make([][]string, 0, len(buckets))
	for _, bucket := range buckets {
		created := ""
		if bucket.CreationDate != nil {
			created = bucket.CreationDate.Format(time.RFC3339)
		}
		rows = append(rows, []string{bucket.Name, bucket.Region, created})
	}
	return output.Table(cmd.OutOrStdout(), []string{"BUCKET", "REGION", "CREATION DATE"}, rows)
}

// isInteractiveTerminal keeps table output friendly to pipes, files and automation.
func isInteractiveTerminal() bool {
	in, inErr := os.Stdin.Stat()
	out, outErr := os.Stdout.Stat()
	return inErr == nil && outErr == nil &&
		in.Mode()&os.ModeCharDevice != 0 && out.Mode()&os.ModeCharDevice != 0
}
