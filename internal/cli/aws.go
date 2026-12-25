package cli

import (
	"context"

	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
)

func loadAWSConfig(ctx context.Context, settings config.Config) (awsconfig.Config, error) {
	opts := make([]func(*awsconfig.LoadOptions) error, 0, 2)
	if settings.Profile != "" {
		opts = append(opts, awsconfig.WithSharedConfigProfile(settings.Profile))
	}
	if settings.Region != "" {
		opts = append(opts, awsconfig.WithRegion(settings.Region))
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil { return awsconfig.Config{}, apperr.Wrap("load AWS configuration", err) }
	return cfg, nil
}
