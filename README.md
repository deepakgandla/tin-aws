# tin-aws

**tin-aws** is an open-source engineering toolkit for AWS.

> One CLI to discover, analyze, troubleshoot, optimize and safely operate AWS environments.

The project is being built incrementally to cover AWS services broadly. It is not intended to replace the AWS CLI. `tin-aws` focuses on higher-level engineering workflows and actionable insight.

## Status

Early development — v0.7.0 with interactive EC2 instance and S3 bucket browsers.

Implemented:
- `tin-aws version`
- `tin-aws account` — read-only STS caller identity lookup
- `tin-aws services` — roadmap of planned and partially implemented service modules
- `tin-aws doctor` — local AWS configuration and credential check
- `tin-aws ec2 instances` — interactive EC2 instance browser with keyboard navigation, highlighted selection and detailed instance information; JSON output remains script-friendly
- `tin-aws ec2 security-groups` — read-only security group inventory with ingress and egress rule details
- `tin-aws ec2 volumes` — read-only EBS volume inventory with attachment details
- `tin-aws s3 buckets` — interactive S3 bucket browser with keyboard navigation, highlighted selection, and bucket configuration details (versioning, encryption, public access block and lifecycle); JSON output remains script-friendly
- Shared configuration validation for profile, region, output and log level
- Reusable JSON and aligned table output
- Structured JSON logging to stderr
- Wrapped application errors that preserve their underlying causes
- Unit tests for configuration, output, logging, error handling, AWS inventory pagination/mapping and interactive EC2 and S3 navigation

## Safety model

- Read-only by default.
- Write operations, when introduced, will require explicit commands and clear confirmation.
- Never ask users to paste AWS access keys or secrets.
- Use the standard AWS SDK for Go v2 credential provider chain.
- Do not send customer data to external services.

## Requirements

- Go 1.23+
- AWS credentials configured through an AWS profile, environment, IAM role, or another supported AWS SDK credential provider.
- AWS STS access for `tin-aws account` and the authentication portion of `tin-aws doctor`.
- EC2 `ec2:DescribeInstances` permission for `tin-aws ec2 instances`.
- EC2 `ec2:DescribeSecurityGroups` permission for `tin-aws ec2 security-groups`.
- EC2 `ec2:DescribeVolumes` permission for `tin-aws ec2 volumes`.
- S3 `s3:ListAllMyBuckets` permission for `tin-aws s3 buckets`.
- S3 `s3:GetBucketVersioning`, `s3:GetEncryptionConfiguration`, `s3:GetBucketPublicAccessBlock` and `s3:GetLifecycleConfiguration` permissions to display bucket configuration details. Individual configuration fields may show as unavailable when access is denied or the configuration is not set.

## Build from source

```bash
git clone https://github.com/deepakgandla/tin-aws.git
cd tin-aws
go mod tidy
go test ./...
go build -o tin-aws .
```

## Usage

```bash
tin-aws version
tin-aws services
tin-aws account
tin-aws account --profile production --region ap-south-1
tin-aws account --output json
tin-aws doctor
tin-aws ec2 instances --region ap-south-1 # interactive browser in a terminal
tin-aws ec2 instances --profile production --region us-east-1 --output json
tin-aws ec2 security-groups --region ap-south-1
tin-aws ec2 security-groups --region ap-south-1 --output json
tin-aws ec2 volumes --region ap-south-1
tin-aws ec2 volumes --region ap-south-1 --output json
tin-aws s3 buckets --region ap-south-1 # interactive browser in a terminal
tin-aws s3 buckets --region ap-south-1 --output json # non-interactive JSON
tin-aws services --log-level debug
```

Global flags:
- `--profile`: AWS named profile.
- `--region`: AWS region override.
- `--output`: `table` (default) or `json`.
- `--log-level`: `debug`, `info`, `warn` (default), or `error`.

In the interactive EC2 instance and S3 bucket browsers, use ↑/↓ to move the highlighted selection, Enter to open details, Esc or Backspace to return, and q to quit. When stdout is not a terminal, the commands print regular tables instead.

Logs are written as structured JSON to stderr; command results go to stdout so they can be piped or redirected independently.

`tin-aws account` calls only `sts:GetCallerIdentity`. EC2 inventory commands call only their corresponding Describe APIs. `tin-aws s3 buckets` uses S3 read-only listing and bucket-configuration APIs. These commands do not create, update, or delete AWS resources.

## Roadmap

1. Foundation: CLI, configuration, profiles, regions, output and safety conventions.
2. Core services: expand EC2 and S3 inventory, then IAM, VPC, RDS, Lambda and CloudWatch.
3. Advanced services: OpenSearch, MSK, Kinesis, ECS, EKS and more.
4. Intelligence: troubleshooting, cost analysis, configuration analysis and security checks.
5. Distribution: CI, release binaries, package managers and documentation.

Service coverage will expand progressively. The long-term goal is broad AWS service coverage without sacrificing quality or safety.

## Contributing

Contributions are welcome. Please open an issue to discuss significant changes before submitting a pull request. All new AWS operations must document required IAM permissions and whether they are read-only or mutating.

## License

MIT. See [LICENSE](LICENSE).
