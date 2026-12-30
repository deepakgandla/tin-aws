package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type s3BucketDetails struct {
	Versioning string
	Encryption string
	PublicAccessBlock string
	Lifecycle string
}

type s3BucketDetailsAPI interface {
	s3ObjectBrowserAPI
	GetBucketVersioning(context.Context, *s3.GetBucketVersioningInput, ...func(*s3.Options)) (*s3.GetBucketVersioningOutput, error)
	GetBucketEncryption(context.Context, *s3.GetBucketEncryptionInput, ...func(*s3.Options)) (*s3.GetBucketEncryptionOutput, error)
	GetPublicAccessBlock(context.Context, *s3.GetPublicAccessBlockInput, ...func(*s3.Options)) (*s3.GetPublicAccessBlockOutput, error)
	GetBucketLifecycleConfiguration(context.Context, *s3.GetBucketLifecycleConfigurationInput, ...func(*s3.Options)) (*s3.GetBucketLifecycleConfigurationOutput, error)
}

type s3DetailsLoadedMsg struct {
	details s3BucketDetails
}

type s3DetailsFailedMsg struct {
	err error
}

type s3BrowserModel struct {
	buckets []s3BucketInfo
	selected int
	showDetails bool
	showObjects bool
	objects s3ObjectBrowserModel
	loading bool
	details s3BucketDetails
	err string
	client s3BucketDetailsAPI
	ctx context.Context
	height int
}

var (
	s3SelectedStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FFFFFF")).
		Background(lipgloss.Color("#2563EB")).
		Bold(true).
		Padding(0, 1)
	s3TitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#38BDF8"))
	s3MutedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8"))
)

func newS3BrowserModel(ctx context.Context, client s3BucketDetailsAPI, buckets []s3BucketInfo) s3BrowserModel {
	return s3BrowserModel{ctx: ctx, client: client, buckets: buckets}
}

func (m s3BrowserModel) Init() tea.Cmd { return nil }

func (m s3BrowserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.showObjects {
		updated, cmd := m.objects.Update(msg)
		if objects, ok := updated.(s3ObjectBrowserModel); ok {
			m.objects = objects
			if m.objects.exitToParent {
				m.showObjects = false
				m.objects.exitToParent = false
			}
		}
		return m, cmd
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case tea.KeyMsg:
		if m.showDetails {
			switch msg.String() {
			case "esc", "backspace", "left":
				m.showDetails = false
				m.err = ""
				return m, nil
			case "q", "ctrl+c":
				return m, tea.Quit
			}
			return m, nil
		}
		switch msg.String() {
		case "up", "k":
			if m.selected > 0 { m.selected-- }
		case "down", "j":
			if m.selected < len(m.buckets)-1 { m.selected++ }
		case "o":
			if len(m.buckets) > 0 {
				bucket := m.buckets[m.selected]
				m.objects = newS3ObjectBrowserModel(m.ctx, m.client, bucket.Name, "")
				m.showObjects = true
				return m, m.objects.Init()
			}
		case "enter":
			if len(m.buckets) > 0 {
				m.showDetails = true
				m.loading = true
				m.err = ""
				bucket := m.buckets[m.selected]
				return m, m.loadDetails(bucket.Name)
			}
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case s3DetailsLoadedMsg:
		m.loading = false
		m.details = msg.details
	case s3DetailsFailedMsg:
		m.loading = false
		m.err = msg.err.Error()
	}
	return m, nil
}

func (m s3BrowserModel) loadDetails(bucket string) tea.Cmd {
	return func() tea.Msg {
		details, err := loadS3BucketDetails(m.ctx, m.client, bucket)
		if err != nil { return s3DetailsFailedMsg{err: err} }
		return s3DetailsLoadedMsg{details: details}
	}
}

func (m s3BrowserModel) View() string {
	if m.showObjects { return m.objects.View() }
	if m.showDetails { return m.detailsView() }
	var b strings.Builder
	b.WriteString(s3TitleStyle.Render("S3 BUCKETS"))
	b.WriteString("\n")
	b.WriteString(s3MutedStyle.Render("↑/↓ Navigate   Enter Details   o Objects   q Quit"))
	b.WriteString("\n\n")
	if len(m.buckets) == 0 {
		b.WriteString("No buckets found.\n")
	} else {
		visibleRows := m.height - 6
		if visibleRows < 1 { visibleRows = len(m.buckets) }
		start := 0
		if m.selected >= visibleRows { start = m.selected - visibleRows + 1 }
		end := start + visibleRows
		if end > len(m.buckets) { end = len(m.buckets) }
		for i := start; i < end; i++ {
			bucket := m.buckets[i]
			line := fmt.Sprintf("%-48s  %-18s  %s", bucket.Name, bucket.Region, formatS3Date(bucket.CreationDate))
			if i == m.selected { b.WriteString(s3SelectedStyle.Render("› "+line)) } else { b.WriteString("  "+line) }
			b.WriteString("\n")
		}
	}
	return b.String()
}

func (m s3BrowserModel) detailsView() string {
	bucket := m.buckets[m.selected]
	var b strings.Builder
	b.WriteString(s3TitleStyle.Render("S3 BUCKET DETAILS"))
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "Name:                 %s\n", bucket.Name)
	fmt.Fprintf(&b, "Region:               %s\n", bucket.Region)
	fmt.Fprintf(&b, "Creation date:        %s\n", formatS3Date(bucket.CreationDate))
	b.WriteString("\n")
	if m.loading {
		b.WriteString("Loading bucket configuration...\n")
	} else if m.err != "" {
		fmt.Fprintf(&b, "Could not load configuration: %s\n", m.err)
	} else {
		fmt.Fprintf(&b, "Versioning:           %s\n", m.details.Versioning)
		fmt.Fprintf(&b, "Default encryption:   %s\n", m.details.Encryption)
		fmt.Fprintf(&b, "Public access block:  %s\n", m.details.PublicAccessBlock)
		fmt.Fprintf(&b, "Lifecycle:            %s\n", m.details.Lifecycle)
	}
	b.WriteString("\n")
	b.WriteString(s3MutedStyle.Render("Esc / Backspace Return to buckets   q Quit"))
	return b.String()
}

func formatS3Date(value *time.Time) string {
	if value == nil { return "unknown" }
	return value.Format(time.RFC3339)
}

func loadS3BucketDetails(ctx context.Context, client s3BucketDetailsAPI, bucket string) (s3BucketDetails, error) {
	d := s3BucketDetails{
		Versioning: "Not enabled",
		Encryption: "Not configured / unavailable",
		PublicAccessBlock: "Not configured / unavailable",
		Lifecycle: "No rules",
	}
	versioning, err := client.GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{Bucket: aws.String(bucket)})
	if err != nil {
		d.Versioning = "Unavailable (" + shortS3Error(err) + ")"
	} else if versioning.Status == types.BucketVersioningStatusEnabled {
		d.Versioning = "Enabled"
	} else if versioning.Status == types.BucketVersioningStatusSuspended {
		d.Versioning = "Suspended"
	}

	encryption, err := client.GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{Bucket: aws.String(bucket)})
	if err == nil && encryption.ServerSideEncryptionConfiguration != nil && len(encryption.ServerSideEncryptionConfiguration.Rules) > 0 {
		rule := encryption.ServerSideEncryptionConfiguration.Rules[0]
		if rule.ApplyServerSideEncryptionByDefault != nil {
			d.Encryption = string(rule.ApplyServerSideEncryptionByDefault.SSEAlgorithm)
			if rule.ApplyServerSideEncryptionByDefault.KMSMasterKeyID != nil { d.Encryption += " (KMS key configured)" }
		}
	} else if err != nil {
		d.Encryption = "Unavailable (" + shortS3Error(err) + ")"
	}

	publicBlock, err := client.GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{Bucket: aws.String(bucket)})
	if err == nil && publicBlock.PublicAccessBlockConfiguration != nil {
		p := publicBlock.PublicAccessBlockConfiguration
		flags := []string{}
		if aws.ToBool(p.BlockPublicAcls) { flags = append(flags, "Block ACLs") }
		if aws.ToBool(p.IgnorePublicAcls) { flags = append(flags, "Ignore ACLs") }
		if aws.ToBool(p.BlockPublicPolicy) { flags = append(flags, "Block policies") }
		if aws.ToBool(p.RestrictPublicBuckets) { flags = append(flags, "Restrict public buckets") }
		if len(flags) == 4 { d.PublicAccessBlock = "All enabled" } else if len(flags) == 0 { d.PublicAccessBlock = "None enabled" } else { d.PublicAccessBlock = strings.Join(flags, ", ") }
	} else if err != nil {
		d.PublicAccessBlock = "Unavailable (" + shortS3Error(err) + ")"
	}

	lifecycle, err := client.GetBucketLifecycleConfiguration(ctx, &s3.GetBucketLifecycleConfigurationInput{Bucket: aws.String(bucket)})
	if err == nil && lifecycle != nil {
		enabled, disabled := 0, 0
		for _, rule := range lifecycle.Rules {
			if rule.Status == types.ExpirationStatusEnabled { enabled++ } else { disabled++ }
		}
		d.Lifecycle = fmt.Sprintf("%d rule(s): %d enabled, %d disabled", len(lifecycle.Rules), enabled, disabled)
	} else if err != nil {
		d.Lifecycle = "Unavailable (" + shortS3Error(err) + ")"
	}
	return d, nil
}

func shortS3Error(err error) string {
	if err == nil { return "" }
	return err.Error()
}
