package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

type s3BucketSecurityAPI interface {
	GetPublicAccessBlock(context.Context, *s3.GetPublicAccessBlockInput, ...func(*s3.Options)) (*s3.GetPublicAccessBlockOutput, error)
	GetBucketPolicyStatus(context.Context, *s3.GetBucketPolicyStatusInput, ...func(*s3.Options)) (*s3.GetBucketPolicyStatusOutput, error)
	GetBucketEncryption(context.Context, *s3.GetBucketEncryptionInput, ...func(*s3.Options)) (*s3.GetBucketEncryptionOutput, error)
	GetBucketVersioning(context.Context, *s3.GetBucketVersioningInput, ...func(*s3.Options)) (*s3.GetBucketVersioningOutput, error)
	GetBucketLogging(context.Context, *s3.GetBucketLoggingInput, ...func(*s3.Options)) (*s3.GetBucketLoggingOutput, error)
}

type s3SecurityCheck struct {
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
}

type s3BucketSecurityInfo struct {
	Bucket string `json:"bucket"`
	PublicAccessBlock s3SecurityCheck `json:"public_access_block"`
	BucketPolicy s3SecurityCheck `json:"bucket_policy"`
	DefaultEncryption s3SecurityCheck `json:"default_encryption"`
	Versioning s3SecurityCheck `json:"versioning"`
	ServerAccessLogging s3SecurityCheck `json:"server_access_logging"`
	Findings []string `json:"findings,omitempty"`
}

func newS3SecurityCommand(settings *config.Config) *cobra.Command {
	return &cobra.Command{
		Use: "security BUCKET",
		Short: "Analyze S3 bucket security controls",
		Long: "Checks public access block, bucket policy public status, default encryption, versioning and server access logging. Each check reports unavailable permissions independently. Requires s3:GetBucketPublicAccessBlock, s3:GetBucketPolicyStatus, s3:GetEncryptionConfiguration, s3:GetBucketVersioning and s3:GetBucketLogging.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil { return err }
			if cfg.Region == "" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
			info := inspectS3BucketSecurity(cmd.Context(), s3.NewFromConfig(cfg), args[0])
			return renderS3BucketSecurity(cmd, settings.Output, info)
		},
	}
}

func inspectS3BucketSecurity(ctx context.Context, client s3BucketSecurityAPI, bucket string) s3BucketSecurityInfo {
	info := s3BucketSecurityInfo{Bucket: bucket, Findings: []string{}}
	input := &s3.GetPublicAccessBlockInput{Bucket: aws.String(bucket)}
	result, err := client.GetPublicAccessBlock(ctx, input)
	switch {
	case err != nil && s3ErrorCode(err) == "NoSuchPublicAccessBlockConfiguration":
		info.PublicAccessBlock = s3SecurityCheck{Status:"not_configured", Detail:"No bucket-level public access block configuration"}
	case err != nil:
		info.PublicAccessBlock = s3SecurityCheck{Status:"unavailable", Detail:err.Error()}
	case result == nil || result.PublicAccessBlockConfiguration == nil:
		info.PublicAccessBlock = s3SecurityCheck{Status:"unknown", Detail:"AWS returned no configuration"}
	default:
		p := result.PublicAccessBlockConfiguration
		all := aws.ToBool(p.BlockPublicAcls) && aws.ToBool(p.IgnorePublicAcls) && aws.ToBool(p.BlockPublicPolicy) && aws.ToBool(p.RestrictPublicBuckets)
		info.PublicAccessBlock = s3SecurityCheck{Status:boolStatus(all), Detail:fmt.Sprintf("BlockPublicAcls=%t, IgnorePublicAcls=%t, BlockPublicPolicy=%t, RestrictPublicBuckets=%t", aws.ToBool(p.BlockPublicAcls), aws.ToBool(p.IgnorePublicAcls), aws.ToBool(p.BlockPublicPolicy), aws.ToBool(p.RestrictPublicBuckets))}
		if !all { info.Findings = append(info.Findings, "One or more S3 Block Public Access settings are disabled") }
	}

	policy, err := client.GetBucketPolicyStatus(ctx, &s3.GetBucketPolicyStatusInput{Bucket:aws.String(bucket)})
	switch {
	case err != nil && s3ErrorCode(err) == "NoSuchBucketPolicy":
		info.BucketPolicy = s3SecurityCheck{Status:"no_policy", Detail:"No bucket policy is configured"}
	case err != nil:
		info.BucketPolicy = s3SecurityCheck{Status:"unavailable", Detail:err.Error()}
	case policy == nil || policy.PolicyStatus == nil:
		info.BucketPolicy = s3SecurityCheck{Status:"unknown"}
	case aws.ToBool(policy.PolicyStatus.IsPublic):
		info.BucketPolicy = s3SecurityCheck{Status:"public", Detail:"AWS classifies the bucket policy as public"}
		info.Findings = append(info.Findings, "Bucket policy is classified as public")
	default:
		info.BucketPolicy = s3SecurityCheck{Status:"not_public", Detail:"AWS does not classify the bucket policy as public"}
	}

	encryption, err := client.GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{Bucket:aws.String(bucket)})
	switch {
	case err != nil && s3ErrorCode(err) == "ServerSideEncryptionConfigurationNotFoundError":
		info.DefaultEncryption = s3SecurityCheck{Status:"not_configured", Detail:"No bucket default encryption rule"}
		info.Findings = append(info.Findings, "Bucket default encryption is not configured")
	case err != nil:
		info.DefaultEncryption = s3SecurityCheck{Status:"unavailable", Detail:err.Error()}
	case encryption == nil || encryption.ServerSideEncryptionConfiguration == nil || len(encryption.ServerSideEncryptionConfiguration.Rules) == 0:
		info.DefaultEncryption = s3SecurityCheck{Status:"unknown"}
	default:
		rule := encryption.ServerSideEncryptionConfiguration.Rules[0]
		algorithm := ""
		if rule.ApplyServerSideEncryptionByDefault != nil { algorithm = string(rule.ApplyServerSideEncryptionByDefault.SSEAlgorithm) }
		info.DefaultEncryption = s3SecurityCheck{Status:"enabled", Detail:algorithm}
	}

	versioning, err := client.GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{Bucket:aws.String(bucket)})
	if err != nil {
		info.Versioning = s3SecurityCheck{Status:"unavailable", Detail:err.Error()}
	} else if versioning != nil && versioning.Status == types.BucketVersioningStatusEnabled {
		info.Versioning = s3SecurityCheck{Status:"enabled"}
	} else if versioning != nil && versioning.Status == types.BucketVersioningStatusSuspended {
		info.Versioning = s3SecurityCheck{Status:"suspended"}
		info.Findings = append(info.Findings, "Bucket versioning is suspended")
	} else {
		info.Versioning = s3SecurityCheck{Status:"disabled", Detail:"Versioning is not enabled"}
		info.Findings = append(info.Findings, "Bucket versioning is not enabled")
	}

	logging, err := client.GetBucketLogging(ctx, &s3.GetBucketLoggingInput{Bucket:aws.String(bucket)})
	if err != nil {
		info.ServerAccessLogging = s3SecurityCheck{Status:"unavailable", Detail:err.Error()}
	} else if logging != nil && logging.LoggingEnabled != nil && aws.ToString(logging.LoggingEnabled.TargetBucket) != "" {
		info.ServerAccessLogging = s3SecurityCheck{Status:"enabled", Detail:fmt.Sprintf("Target bucket: %s", aws.ToString(logging.LoggingEnabled.TargetBucket))}
	} else {
		info.ServerAccessLogging = s3SecurityCheck{Status:"disabled", Detail:"Server access logging is not enabled"}
		info.Findings = append(info.Findings, "Server access logging is not enabled")
	}
	return info
}

func s3ErrorCode(err error) string {
	var apiErr interface{ ErrorCode() string }
	if errors.As(err, &apiErr) { return apiErr.ErrorCode() }
	return ""
}

func boolStatus(value bool) string {
	if value { return "enabled" }
	return "partially_disabled"
}

func renderS3BucketSecurity(cmd *cobra.Command, format string, info s3BucketSecurityInfo) error {
	if format == "json" { return output.JSON(cmd.OutOrStdout(), info) }
	rows := [][]string{
		{"Public access block", info.PublicAccessBlock.Status, info.PublicAccessBlock.Detail},
		{"Bucket policy", info.BucketPolicy.Status, info.BucketPolicy.Detail},
		{"Default encryption", info.DefaultEncryption.Status, info.DefaultEncryption.Detail},
		{"Versioning", info.Versioning.Status, info.Versioning.Detail},
		{"Server access logging", info.ServerAccessLogging.Status, info.ServerAccessLogging.Detail},
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "S3 bucket security: %s\n", info.Bucket); err != nil { return err }
	if err := output.Table(cmd.OutOrStdout(), []string{"CONTROL", "STATUS", "DETAIL"}, rows); err != nil { return err }
	if len(info.Findings) == 0 { return nil }
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "\nFindings"); err != nil { return err }
	findingRows := make([][]string, 0, len(info.Findings))
	for _, finding := range info.Findings { findingRows = append(findingRows, []string{finding}) }
	return output.Table(cmd.OutOrStdout(), []string{"REVIEW"}, findingRows)
}
