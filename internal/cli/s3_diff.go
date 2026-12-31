package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/deepakgandla/tin-aws/internal/apperr"
	"github.com/deepakgandla/tin-aws/internal/config"
	"github.com/deepakgandla/tin-aws/internal/output"
	"github.com/spf13/cobra"
)

const s3DiffMaxBytes int64 = 256 * 1024
const s3DiffMaxLines = 4000

type s3VersionDiffAPI interface {
	GetObject(context.Context, *s3.GetObjectInput, ...func(*s3.Options)) (*s3.GetObjectOutput, error)
}

type s3DiffLine struct {
	Line int    `json:"line"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type s3VersionDiff struct {
	Bucket       string        `json:"bucket"`
	Key          string        `json:"key"`
	LeftVersion  string        `json:"left_version"`
	RightVersion string        `json:"right_version"`
	LeftBytes    int64         `json:"left_bytes"`
	RightBytes   int64         `json:"right_bytes"`
	Changes      []s3DiffLine  `json:"changes"`
	Truncated    bool          `json:"truncated"`
}

func newS3DiffCommand(settings *config.Config) *cobra.Command {
	var leftVersion, rightVersion string
	cmd := &cobra.Command{
		Use: "diff BUCKET KEY",
		Short: "Compare two S3 object versions without downloading complete objects",
		Long: "Fetches at most 256 KiB from each selected version using ranged reads and compares text lines in memory. It never writes object content to disk. Requires s3:GetObjectVersion for the object.",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if leftVersion == "" || rightVersion == "" { return fmt.Errorf("both --left and --right version IDs are required") }
			if leftVersion == rightVersion { return fmt.Errorf("left and right version IDs must be different") }
			cfg, err := loadAWSConfig(cmd.Context(), *settings)
			if err != nil { return err }
			if cfg.Region == "" { return fmt.Errorf("AWS region is not configured; pass --region or configure a default region") }
			result, err := compareS3Versions(cmd.Context(), s3.NewFromConfig(cfg), args[0], args[1], leftVersion, rightVersion)
			if err != nil { return apperr.Wrap("compare S3 object versions", err) }
			if settings.Output == "json" { return output.JSON(cmd.OutOrStdout(), result) }
			return renderS3VersionDiff(cmd.OutOrStdout(), result)
		},
	}
	cmd.Flags().StringVar(&leftVersion, "left", "", "Older or baseline version ID")
	cmd.Flags().StringVar(&rightVersion, "right", "", "Newer or comparison version ID")
	return cmd
}

func readS3Version(ctx context.Context, client s3VersionDiffAPI, bucket, key, version string) ([]byte, int64, error) {
	out, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(key), VersionId: aws.String(version), Range: aws.String(fmt.Sprintf("bytes=0-%d", s3DiffMaxBytes-1))})
	if err != nil { return nil, 0, fmt.Errorf("read version %q: %w", version, err) }
	defer out.Body.Close()
	data, err := io.ReadAll(io.LimitReader(out.Body, s3DiffMaxBytes+1))
	if err != nil { return nil, 0, fmt.Errorf("read version %q body: %w", version, err) }
	return data, aws.ToInt64(out.ContentLength), nil
}

func compareS3Versions(ctx context.Context, client s3VersionDiffAPI, bucket, key, left, right string) (s3VersionDiff, error) {
	a, _, err := readS3Version(ctx, client, bucket, key, left)
	if err != nil { return s3VersionDiff{}, err }
	b, _, err := readS3Version(ctx, client, bucket, key, right)
	if err != nil { return s3VersionDiff{}, err }
	if int64(len(a)) > s3DiffMaxBytes || int64(len(b)) > s3DiffMaxBytes { return s3VersionDiff{}, fmt.Errorf("object version exceeds the 256 KiB comparison limit") }
	if !utf8.Valid(a) || !utf8.Valid(b) || strings.IndexByte(string(a), 0) >= 0 || strings.IndexByte(string(b), 0) >= 0 {
		return s3VersionDiff{}, fmt.Errorf("binary or non-UTF-8 objects cannot be compared; use the object inspector for metadata")
	}
	if (aSize > s3DiffMaxBytes || bSize > s3DiffMaxBytes) && (len(a) == 0 || len(b) == 0) { return s3VersionDiff{}, fmt.Errorf("unable to retrieve a text range for comparison") }
	oldLines := strings.Split(strings.TrimSuffix(string(a), "\n"), "\n")
	newLines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if len(oldLines) > s3DiffMaxLines || len(newLines) > s3DiffMaxLines { return s3VersionDiff{}, fmt.Errorf("object has more than 4,000 lines in the compared range; narrow the comparison to a smaller text object") }
	changes := diffTextLines(oldLines, newLines)
	return s3VersionDiff{Bucket:bucket, Key:key, LeftVersion:left, RightVersion:right, LeftBytes:int64(len(a)), RightBytes:int64(len(b)), Changes:changes, Truncated:int64(len(a))==s3DiffMaxBytes || int64(len(b))==s3DiffMaxBytes}, nil
}

// diffTextLines uses an LCS table to produce stable line-level additions and removals.
func diffTextLines(oldLines, newLines []string) []s3DiffLine {
	n, m := len(oldLines), len(newLines)
	dp := make([][]int, n+1)
	for i := range dp { dp[i] = make([]int, m+1) }
	for i:=n-1;i>=0;i-- { for j:=m-1;j>=0;j-- { if oldLines[i]==newLines[j] { dp[i][j]=dp[i+1][j+1]+1 } else if dp[i+1][j]>=dp[i][j+1] { dp[i][j]=dp[i+1][j] } else { dp[i][j]=dp[i][j+1] } } }
	changes:=make([]s3DiffLine,0)
	i,j:=0,0
	for i<n || j<m {
		if i<n && j<m && oldLines[i]==newLines[j] { i++;j++;continue }
		if i<n && (j==m || dp[i+1][j]>=dp[i][j+1]) { changes=append(changes,s3DiffLine{Line:i+1,Kind:"removed",Text:oldLines[i]});i++;continue }
		changes=append(changes,s3DiffLine{Line:j+1,Kind:"added",Text:newLines[j]});j++
	}
	return changes
}

func renderS3VersionDiff(w io.Writer, result s3VersionDiff) error {
	if _,err:=fmt.Fprintf(w,"S3 version diff: s3://%s/%s\nLeft: %s (%d bytes read)\nRight: %s (%d bytes read)\n\n",result.Bucket,result.Key,result.LeftVersion,result.LeftBytes,result.RightVersion,result.RightBytes);err!=nil{return err}
	if result.Truncated { if _,err:=fmt.Fprintln(w,"Note: one or both objects exceed 256 KiB; only the initial ranges were compared.");err!=nil{return err} }
	if len(result.Changes)==0 { _,err:=fmt.Fprintln(w,"No line changes found in the compared content.");return err }
	for _,line:=range result.Changes { prefix:="-";if line.Kind=="added"{prefix="+"};if _,err:=fmt.Fprintf(w,"%s %d | %s\n",prefix,line.Line,line.Text);err!=nil{return err} }
	return nil
}

