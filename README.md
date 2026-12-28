# tin-aws

**tin-aws** is an open-source engineering toolkit for AWS.

> One CLI to discover, analyze, troubleshoot, optimize and safely operate AWS environments.

The project is being built incrementally to cover AWS services broadly. It is not intended to replace the AWS CLI. `tin-aws` focuses on higher-level engineering workflows and actionable insight.

## Status

Early development — v0.4.0 EC2 inventory workflows.

Implemented:
- `tin-aws version`
- `tin-aws account` — read-only STS caller identity lookup
- `tin-aws services` — roadmap of planned and partially implemented service modules
- `tin-aws doctor` — local AWS configuration and credential check
- `tin-aws ec2 instances` — read-only EC2 instance inventory for the configured region
- `tin-aws ec2 security-groups` — read-only security group inventory with ingress and egress rule details
- `tin-aws ec2 volumes` — read-only EBS volume inventory with attachment details
- Shared configuration validation for profile, region, output and log level
- Reusable JSON and aligned table output
- Structured JSON logging to stderr
- Wrapped application errors that preserve their underlying causes
- Unit tests for configuration, output, logging, error handling and EC2 pagination/mapping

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

## Build from source

```bash
git clone https://github.com/deepakgandla/tin-aws.git
cd tin-aws
go mod tidy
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
tin-aws ec2 instances --region ap-south-1
tin-aws ec2 instances --profile production --region us-east-1 --output json
tin-aws ec2 security-groups --region ap-south-1
tin-aws ec2 security-groups --region ap-south-1 --output json
tin-aws ec2 volumes --region ap-south-1
tin-aws ec2 volumes --region ap-south-1 --output json
tin-aws services --log-level debug
```

Global flags:
- `--profile`: AWS named profile.
- `--region`: AWS region override.
- `--output`: `table` (default) or `json`.
- `--log-level`: `debug`, `info`, `warn` (default), or `error`.

Logs are written as structured JSON to stderr; command results go to stdout so they can be piped or redirected independently.

`tin-aws account` calls only `sts:GetCallerIdentity`. The EC2 inventory commands call only their corresponding Describe APIs in the selected region. These commands do not create, update, or delete AWS resources.

## Roadmap

1. Foundation: CLI, configuration, profiles, regions, output and safety conventions.
2. Core services: expand EC2 inventory, then S3, IAM, VPC, RDS, Lambda and CloudWatch.
3. Advanced services: OpenSearch, MSK, Kinesis, ECS, EKS and more.
4. Intelligence: troubleshooting, cost analysis, configuration analysis and security checks.
5. Distribution: CI, release binaries, package managers and documentation.

Service coverage will expand progressively. The long-term goal is broad AWS service coverage without sacrificing quality or safety.

## Contributing

Contributions are welcome. Please open an issue to discuss significant changes before submitting a pull request. All new AWS operations must document required IAM permissions and whether they are read-only or mutating.

## License

MIT. See [LICENSE](LICENSE).
