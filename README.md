# tin-aws

**tin-aws** is an open-source engineering toolkit for AWS.

> One CLI to discover, analyze, troubleshoot, optimize and safely operate AWS environments.

The project is being built incrementally to cover AWS services broadly. It is not intended to replace the AWS CLI. `tin-aws` focuses on higher-level engineering workflows and actionable insight.

## Status

Early development — v0.23.0, adding an interactive EC2 topology explorer.

Implemented:
- `tin-aws version`
- `tin-aws account` — read-only STS caller identity lookup
- `tin-aws services` — roadmap of planned and partially implemented service modules
- `tin-aws doctor` — local AWS configuration and credential check
- `tin-aws ec2 instances` — interactive instance browser with state-aware Start, Stop, Reboot and Terminate actions; destructive termination requires two confirmations; JSON output remains script-friendly
- `tin-aws ec2 security-groups` — read-only security group inventory with ingress and egress rule details
- `tin-aws ec2 volumes` — read-only EBS volume inventory with attachment details
- `tin-aws ec2 snapshots` — read-only inventory of EBS snapshots owned by the account
- `tin-aws ec2 network-interfaces` — read-only ENI inventory with IP, attachment, subnet and security group details
- `tin-aws ec2 inspect INSTANCE_ID` — inspect an instance and its attached EBS volumes, ENIs and security groups
- `tin-aws ec2 topology INSTANCE_ID` — interactive EC2 topology explorer with Overview, Network, Security and Storage views, resource details, search, refresh and configuration findings; use `--plain` for the static report or `--output json` for automation
- `tin-aws ec2 health INSTANCE_ID` — inspect EC2 instance and system status checks plus scheduled events\n- `tin-aws ec2 console-output INSTANCE_ID` — retrieve the latest EC2 system console output for boot troubleshooting
- `tin-aws s3 buckets` — interactive S3 bucket browser; press Enter for the existing versioning, encryption, public access block and lifecycle details, or `o` to browse that bucket's objects and preview supported text files
- `tin-aws s3 objects BUCKET --prefix PREFIX` — interactive folder-like prefix navigation and object metadata/content preview (up to 64 KiB, streamed in memory without saving the object); table/JSON inventory remains available for non-interactive use
- `tin-aws s3 inspect BUCKET KEY` — inspect object headers, encryption, version and user metadata without downloading contents
- `tin-aws s3 security BUCKET` — analyze public access block, bucket policy status, default encryption, versioning and server access logging\n- `tin-aws s3 versions BUCKET KEY` — list exact-key object versions and delete markers\n- `tin-aws s3 tags BUCKET KEY` — inspect object tags without retrieving object content\n- `tin-aws s3 diff BUCKET KEY --left VERSION_ID --right VERSION_ID` — compare two historical text-object versions in memory using ranged reads (up to 256 KiB per version; no local files)
- `tin-aws rds instances` — interactive RDS DB instance browser with engine, endpoint, storage, availability, encryption, network and parameter group details
- `tin-aws cloudwatch alarms` — interactive metric alarm browser with state, metric, threshold, evaluation and action details
- `tin-aws cloudwatch log-groups --prefix PREFIX` — read-only CloudWatch Logs group inventory with retention, storage, filters and KMS metadata
- `tin-aws cloudwatch events LOG_GROUP` — search log events by filter pattern, stream prefix and RFC3339 time range
- `tin-aws cloudwatch insights start LOG_GROUP` and `tin-aws cloudwatch insights results QUERY_ID` — start asynchronous Logs Insights queries and retrieve their status/results
- `tin-aws msk clusters` — list provisioned and serverless MSK clusters, with optional name-prefix filtering
- `tin-aws msk describe CLUSTER_ARN` — inspect Kafka version, broker count/type/storage, authentication, encryption, monitoring and subnets
- `tin-aws msk brokers CLUSTER_ARN` — inspect individual broker IDs, instance types, private IPs, subnets, ENIs, Kafka versions and client endpoints
- `tin-aws msk topics CLUSTER_ARN` — list Kafka topics, partition counts, replication factors and offline partitions
- `tin-aws msk consumer-groups CLUSTER_ARN` and `tin-aws msk consumer-groups describe CLUSTER_ARN GROUP_ID` — inspect consumer group state, protocol and member clients
- `tin-aws msk consumer-groups lag CLUSTER_ARN GROUP_ID` — calculate per-partition committed offsets, log-end offsets and consumer lag, with a total
- Shared configuration validation for profile, region, output and log level
- Reusable JSON and aligned table output
- Structured JSON logging to stderr
- Wrapped application errors that preserve their underlying causes
- Unit tests for configuration, output, logging, error handling, AWS inventory pagination/mapping and interactive EC2/S3 behavior

## Safety model

- Inventory and analysis commands are read-only by default.
- EC2 instance state changes are explicit interactive actions and require confirmation.
- Terminating an instance requires a second, separate confirmation.
- Never ask users to paste AWS access keys or secrets.
- Use the standard AWS SDK for Go v2 credential provider chain.
- Do not send customer data to external services.

## Requirements

- Go 1.23+
- AWS credentials configured through an AWS profile, environment, IAM role, or another supported AWS SDK credential provider.
- AWS STS access for `tin-aws account` and the authentication portion of `tin-aws doctor`.
- EC2 `ec2:DescribeInstances` for the instance browser and refresh.
- EC2 `ec2:StartInstances`, `ec2:StopInstances`, `ec2:RebootInstances` and `ec2:TerminateInstances` for the corresponding interactive actions.
- EC2 `ec2:DescribeSecurityGroups` for security group inventory.
- EC2 `ec2:DescribeVolumes` for EBS volume inventory.
- EC2 `ec2:DescribeSnapshots` for account-owned EBS snapshot inventory.
- EC2 `ec2:DescribeNetworkInterfaces` for ENI inventory.
- EC2 `ec2:DescribeInstances` for instance resource inspection and topology.
- EC2 `ec2:DescribeSubnets`, `ec2:DescribeRouteTables`, `ec2:DescribeNetworkAcls`, `ec2:DescribeSecurityGroups` and `ec2:DescribeVolumes` for EC2 topology inspection.
- EC2 `ec2:DescribeInstanceStatus` for EC2 health diagnostics.\n- EC2 `ec2:GetConsoleOutput` for instance console output.
- S3 `s3:ListAllMyBuckets` and bucket configuration read permissions for the S3 browser.
- S3 `s3:ListBucket` for object inventory (bucket-scoped).
- S3 `s3:GetObject` for object metadata and bounded content preview (object-scoped).\n- S3 `s3:ListBucketVersions` for object version history (bucket-scoped).\n- S3 `s3:GetObjectTagging` for object tags (object-scoped).\n- S3 `s3:GetObjectVersion` for reading selected historical object versions during `s3 diff` (object-scoped).
- S3 `s3:GetBucketPublicAccessBlock`, `s3:GetBucketPolicyStatus`, `s3:GetEncryptionConfiguration`, `s3:GetBucketVersioning` and `s3:GetBucketLogging` for bucket security analysis.
- RDS `rds:DescribeDBInstances` for the RDS instance browser.
- CloudWatch `cloudwatch:DescribeAlarms` for metric alarm inventory.
- CloudWatch Logs `logs:DescribeLogGroups` for log group inventory.
- CloudWatch Logs `logs:FilterLogEvents` for log event search.
- CloudWatch Logs `logs:StartQuery` and `logs:GetQueryResults` for Logs Insights queries.
- MSK `kafka:ListClustersV2` for cluster inventory.
- MSK `kafka:DescribeClusterV2` for cluster configuration details.
- MSK `kafka:ListNodes` for broker-level inventory.
- MSK `kafka:GetBootstrapBrokers` plus Kafka data-plane IAM permissions `kafka-cluster:Connect`, `kafka-cluster:DescribeTopic`, and `kafka-cluster:DescribeGroup` for topic and consumer-group inspection. For SCRAM, configure the matching Kafka ACLs.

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
tin-aws doctor
tin-aws ec2 instances --region ap-south-1
tin-aws ec2 instances --profile production --region us-east-1 --output json
tin-aws ec2 security-groups --region ap-south-1
tin-aws ec2 volumes --region ap-south-1
tin-aws ec2 snapshots --region ap-south-1
tin-aws ec2 network-interfaces --region ap-south-1
tin-aws ec2 inspect i-0123456789abcdef0 --region ap-south-1
tin-aws ec2 topology i-0123456789abcdef0 --region ap-south-1\ntin-aws ec2 topology i-0123456789abcdef0 --plain --region ap-south-1
tin-aws ec2 topology i-0123456789abcdef0 --output json --region ap-south-1
tin-aws ec2 health i-0123456789abcdef0 --region ap-south-1\ntin-aws ec2 console-output i-0123456789abcdef0 --latest --region ap-south-1
tin-aws s3 buckets --region ap-south-1
tin-aws s3 objects my-bucket --prefix application/ --region ap-south-1\n# In a terminal: Enter opens folders and previews text objects; Backspace navigates to the parent prefix
tin-aws s3 inspect my-bucket application/config.json --region ap-south-1
tin-aws s3 security my-bucket --region ap-south-1\ntin-aws s3 versions my-bucket application/config.json --region ap-south-1\ntin-aws s3 tags my-bucket application/config.json --region ap-south-1\ntin-aws s3 diff my-bucket application/config.json --left VERSION_ID_1 --right VERSION_ID_2 --region ap-south-1
tin-aws rds instances --region ap-south-1
tin-aws cloudwatch alarms --region ap-south-1
tin-aws cloudwatch log-groups --prefix /aws/lambda/ --region ap-south-1
tin-aws cloudwatch events /aws/lambda/api --filter-pattern 'ERROR' --start-time 2026-12-30T10:00:00Z --end-time 2026-12-30T11:00:00Z --limit 500 --region ap-south-1
tin-aws cloudwatch insights start /aws/lambda/api --query 'fields @timestamp, @message | filter @message like /ERROR/' --start-time 2026-12-30T10:00:00Z --end-time 2026-12-30T11:00:00Z --region ap-south-1
tin-aws cloudwatch insights results QUERY_ID --region ap-south-1
tin-aws msk clusters --region ap-south-1
tin-aws msk clusters --name-prefix production --region ap-south-1
tin-aws msk describe arn:aws:kafka:ap-south-1:123456789012:cluster/example/00000000-0000-0000-0000-000000000000-1 --region ap-south-1
tin-aws msk brokers arn:aws:kafka:ap-south-1:123456789012:cluster/example/00000000-0000-0000-0000-000000000000-1 --region ap-south-1
tin-aws msk topics arn:aws:kafka:ap-south-1:123456789012:cluster/example/00000000-0000-0000-0000-000000000000-1 --region ap-south-1
tin-aws msk consumer-groups arn:aws:kafka:ap-south-1:123456789012:cluster/example/00000000-0000-0000-0000-000000000000-1 --region ap-south-1
tin-aws msk consumer-groups describe arn:aws:kafka:ap-south-1:123456789012:cluster/example/00000000-0000-0000-0000-000000000000-1 my-consumer-group --region ap-south-1
tin-aws msk consumer-groups lag arn:aws:kafka:ap-south-1:123456789012:cluster/example/00000000-0000-0000-0000-000000000000-1 my-consumer-group --region ap-south-1
```

In the interactive EC2 browser, use ↑/↓ to select an instance, Enter for details, and `a` to open state-appropriate actions. Select an action and confirm with `y`; Terminate requires an additional `t` confirmation. Use `r` to refresh and `q` to quit. Running instances support Stop, Reboot and Terminate; stopped instances support Start and Terminate. Transitional and terminated states expose no actions. JSON output is non-interactive.

In the interactive S3 bucket browser, use ↑/↓ (or `j`/`k`) to select a bucket, Enter to view its existing configuration details, or `o` to browse its objects. In the object browser, use ↑/↓ (or `j`/`k`) to navigate. Enter opens a prefix like a folder or inspects an object; Backspace/← moves to the parent prefix. Text-like objects show a bounded preview of at most 64 KiB fetched with an HTTP byte range and held in memory only; the complete object is never downloaded or written to disk. Binary and unknown content types show metadata without a content preview. Esc returns from object preview; Backspace/← at the bucket root returns to the bucket list. `q` quits. Use `--output json` for non-interactive inventory.\n\nIn the interactive RDS browser, use ↑/↓ to select a DB instance, Enter for details, Esc to return, and `q` to quit. JSON output is non-interactive.

In the interactive CloudWatch alarm browser, use ↑/↓ to select a metric alarm, Enter for details, Esc to return, and `q` to quit. The browser currently lists metric alarms (not composite alarms); JSON output is non-interactive.

MSK Kafka data-plane commands use the cluster bootstrap endpoint selected from the cluster ARN. IAM authentication is the default and uses the AWS SDK credential chain; SCRAM-SHA-256 and SCRAM-SHA-512 are also supported. For SCRAM, set `TIN_AWS_KAFKA_PASSWORD` in the environment and pass `--username`; never put passwords in command-line arguments. All Kafka metadata and consumer-group commands are read-only and use TLS.

The interactive EC2 topology explorer supports Overview, Network, Security and Storage views. Use arrow keys or Tab to switch views, ↑/↓ (or j/k) to select resources, Enter for details, `/` to filter, `t` to jump to network topology, `r` to refresh AWS data, and `q` to quit. `--plain` prints the static topology report; `--output json` remains non-interactive. The EC2 snapshot and network interface commands, S3 object listing, and CloudWatch Logs group listing support table and JSON output. S3 object listing accepts `--prefix`; CloudWatch log group listing accepts `--prefix`. These inventory and inspection commands are read-only. EC2 instance inspection combines instance details with attached EBS and network resources. EC2 console output is retrieved from the system console buffer and is useful for boot troubleshooting; availability and refresh timing are controlled by EC2. S3 version history includes delete markers and is filtered to the exact requested key. S3 object tags are read without retrieving object content. S3 version diff compares two explicitly selected historical versions using ranged reads, with a 256 KiB per-version and 4,000-lines-per-version safety limit; binary objects are rejected and object data is never written to disk. S3 object inspection uses HeadObject; the interactive object browser streams at most the first 64 KiB of supported text objects for preview and never saves the object locally. Binary or unknown content types are not previewed. CloudWatch event search supports an optional filter pattern, stream prefix, RFC3339 time bounds and result limit. S3 security analysis runs checks independently and reports controls that are unavailable due to missing permissions. Logs Insights queries are asynchronous: start a query, then retrieve results using its query ID.

Global flags:
- `--profile`: AWS named profile.
- `--region`: AWS region override.
- `--output`: `table` (default) or `json`.
- `--log-level`: `debug`, `info`, `warn` (default), or `error`.

Logs are written as structured JSON to stderr; command results go to stdout so they can be piped or redirected independently.

## Roadmap

1. Foundation: CLI, configuration, profiles, regions, output and safety conventions.
2. Core services: expand EC2 and S3 inventory, then IAM, VPC, RDS, Lambda and CloudWatch.
3. Advanced services: expand MSK broker and Kafka data-plane visibility, then OpenSearch, Kinesis, ECS, EKS and more.
4. Intelligence: troubleshooting, cost analysis, configuration analysis and security checks.
5. Distribution: CI, release binaries, package managers and documentation.

## Contributing

Contributions are welcome. Please open an issue to discuss significant changes before submitting a pull request. All new AWS operations must document required IAM permissions and whether they are read-only or mutating.

## License

MIT. See [LICENSE](LICENSE).
