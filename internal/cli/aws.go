package cli

import (
	"context"
	"log/slog"

	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
)

func loadAWSConfig(ctx context.Context, settings config.Config) (awsconfig.Config, error) {
	slog.Debug("loading AWS configuration", "profile", settings.Profile, "region_override", settings.Region)
	opts := make([]func(*awsconfig.LoadOptions) error, 0, 2)
	if settings.Profile != "" {
		opts = append(opts, awsconfig.WithSharedConfigProfile(settings.Profile))
	}
	if settings.Region != "" {
		opts = append(opts, awsconfig.WithRegion(settings.Region))
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return awsconfig.Config{}, apperr.Wrap("load AWS configuration", err)
	}
	slog.Debug("AWS configuration loaded", "region", cfg.Region)
	return cfg, nil
}
