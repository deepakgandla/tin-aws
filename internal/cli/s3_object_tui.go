package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const s3PreviewLimit int64 = 64 * 1024

type s3BrowserEntry struct {
	Name string
	Key string
	Prefix bool
	Size int64
	Modified *time.Time
	StorageClass string
}

type s3ObjectBrowserAPI interface {
	ListObjectsV2(context.Context, *s3.ListObjectsV2Input, ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
	HeadObject(context.Context, *s3.HeadObjectInput, ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	GetObject(context.Context, *s3.GetObjectInput, ...func(*s3.Options)) (*s3.GetObjectOutput, error)
}

type s3BrowserLoadedMsg struct { entries []s3BrowserEntry }
type s3BrowserFailedMsg struct { err error }
type s3PreviewLoadedMsg struct { preview s3ObjectPreview }
type s3PreviewFailedMsg struct { err error }

type s3ObjectPreview struct {
	Key string
	Size int64
	ContentType string
	ETag string
	LastModified string
	Encryption string
	Preview string
	Truncated bool
	Binary bool
}

type s3ObjectBrowserModel struct {
	ctx context.Context
	client s3ObjectBrowserAPI
	bucket string
	prefix string
	entries []s3BrowserEntry
	selected int
	loading bool
	showPreview bool
	previewLoading bool
	preview s3ObjectPreview
	err string
	height int
	exitToParent bool
}

var s3PreviewStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))

func newS3ObjectBrowserModel(ctx context.Context, client s3ObjectBrowserAPI, bucket, prefix string) s3ObjectBrowserModel {
	return s3ObjectBrowserModel{ctx:ctx, client:client, bucket:bucket, prefix:prefix, loading:true}
}

func (m s3ObjectBrowserModel) Init() tea.Cmd { return m.loadEntries() }

func (m s3ObjectBrowserModel) loadEntries() tea.Cmd {
	return func() tea.Msg {
		input := &s3.ListObjectsV2Input{Bucket:aws.String(m.bucket), Prefix:aws.String(m.prefix), Delimiter:aws.String("/"), MaxKeys:aws.Int32(1000)}
		entries := make([]s3BrowserEntry, 0)
		seenTokens := make(map[string]struct{})
		for {
			out, err := m.client.ListObjectsV2(m.ctx, input)
			if err != nil { return s3BrowserFailedMsg{err} }
			for _, p := range out.CommonPrefixes {
				key := aws.ToString(p.Prefix)
				name := strings.TrimPrefix(key, m.prefix)
				entries = append(entries, s3BrowserEntry{Name:name, Key:key, Prefix:true})
			}
			for _, obj := range out.Contents {
				key := aws.ToString(obj.Key)
				if key == m.prefix { continue }
				entries = append(entries, s3BrowserEntry{Name:strings.TrimPrefix(key,m.prefix), Key:key, Size:aws.ToInt64(obj.Size), Modified:obj.LastModified, StorageClass:string(obj.StorageClass)})
			}
			if !aws.ToBool(out.IsTruncated) || out.NextContinuationToken == nil || aws.ToString(out.NextContinuationToken) == "" { break }
			token := aws.ToString(out.NextContinuationToken)
			if _, exists := seenTokens[token]; exists { return s3BrowserFailedMsg{fmt.Errorf("S3 repeated continuation token while listing prefix %q", m.prefix)} }
			seenTokens[token] = struct{}{}
			input.ContinuationToken = out.NextContinuationToken
		}
		return s3BrowserLoadedMsg{entries}
	}
}

func (m s3ObjectBrowserModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
	case s3BrowserLoadedMsg:
		m.loading = false
		m.entries = msg.entries
		m.err = ""
		if m.selected >= len(m.entries) { m.selected = max(0,len(m.entries)-1) }
	case s3BrowserFailedMsg:
		m.loading = false
		m.err = msg.err.Error()
	case s3PreviewLoadedMsg:
		m.previewLoading = false
		m.preview = msg.preview
	case s3PreviewFailedMsg:
		m.previewLoading = false
		m.err = msg.err.Error()
	case tea.KeyMsg:
		if m.showPreview {
			switch msg.String() {
			case "esc","backspace","left": m.showPreview=false; m.err=""
			case "q","ctrl+c": return m,tea.Quit
			}
			return m,nil
		}
		switch msg.String() {
		case "q","ctrl+c": return m,tea.Quit
		case "up","k": if m.selected>0 {m.selected--}
		case "down","j": if m.selected<len(m.entries)-1 {m.selected++}
		case "backspace","left":
			if m.prefix!="" {
				trimmed:=strings.TrimSuffix(m.prefix,"/")
				if i:=strings.LastIndex(trimmed,"/"); i>=0 {m.prefix=trimmed[:i+1]} else {m.prefix=""}
				m.selected=0; m.loading=true; return m,m.loadEntries()
			}
			m.exitToParent = true
			return m,nil
		case "enter":
			if m.loading || len(m.entries)==0 { return m,nil }
			entry:=m.entries[m.selected]
			if entry.Prefix { m.prefix=entry.Key; m.selected=0; m.loading=true; return m,m.loadEntries() }
			m.showPreview=true; m.previewLoading=true; m.err=""
			return m,m.loadPreview(entry.Key)
		}
	}
	return m,nil
}

func (m s3ObjectBrowserModel) loadPreview(key string) tea.Cmd {
	return func() tea.Msg {
		head,err:=m.client.HeadObject(m.ctx,&s3.HeadObjectInput{Bucket:aws.String(m.bucket),Key:aws.String(key)})
		if err!=nil{return s3PreviewFailedMsg{err}}
		p:=s3ObjectPreview{Key:key,Size:aws.ToInt64(head.ContentLength),ContentType:aws.ToString(head.ContentType),ETag:aws.ToString(head.ETag),Encryption:string(head.ServerSideEncryption)}
		if head.LastModified!=nil {p.LastModified=head.LastModified.Format(time.RFC3339)}
		if p.Size==0 {return s3PreviewLoadedMsg{p}}
		if !isS3TextContentType(p.ContentType) {p.Binary=true; p.Preview="Content preview is disabled for binary or unknown content types."; return s3PreviewLoadedMsg{p}}
		end:=s3PreviewLimit-1
		if p.Size-1<end {end=p.Size-1}
		obj,err:=m.client.GetObject(m.ctx,&s3.GetObjectInput{Bucket:aws.String(m.bucket),Key:aws.String(key),Range:aws.String(fmt.Sprintf("bytes=0-%d",end))})
		if err!=nil{return s3PreviewFailedMsg{err}}
		defer obj.Body.Close()
		data,err:=io.ReadAll(io.LimitReader(obj.Body,s3PreviewLimit))
		if err!=nil{return s3PreviewFailedMsg{err}}
		if !utf8.Valid(data) || strings.IndexByte(string(data),0)>=0 {p.Binary=true;p.Preview="Content appears to be binary; preview suppressed."} else {p.Preview=string(data)}
		p.Truncated=p.Size>s3PreviewLimit
		return s3PreviewLoadedMsg{p}
	}
}

func isS3TextContentType(v string) bool {
	v=strings.ToLower(strings.TrimSpace(strings.Split(v,";")[0]))
	return strings.HasPrefix(v,"text/") || strings.Contains(v,"json") || strings.Contains(v,"xml") || strings.Contains(v,"javascript") || strings.Contains(v,"yaml") || strings.Contains(v,"x-www-form-urlencoded")
}

func (m s3ObjectBrowserModel) View() string {
	if m.showPreview {
		var b strings.Builder
		b.WriteString(s3TitleStyle.Render("S3 OBJECT INSPECTOR")+"\n\n")
		fmt.Fprintf(&b,"Bucket: %s\nKey: %s\nSize: %d bytes\nContent-Type: %s\nETag: %s\nLast modified: %s\nEncryption: %s\n\n",m.bucket,m.preview.Key,m.preview.Size,m.preview.ContentType,m.preview.ETag,m.preview.LastModified,m.preview.Encryption)
		if m.previewLoading {b.WriteString("Loading metadata and bounded preview...\n")} else if m.err!="" {fmt.Fprintf(&b,"Error: %s\n",m.err)} else {
			b.WriteString("CONTENT PREVIEW (maximum 64 KiB; object is not saved locally)\n")
			b.WriteString(s3PreviewStyle.Render(m.preview.Preview))
			if m.preview.Truncated {b.WriteString("\n\n[Preview truncated at 64 KiB]")}
		}
		b.WriteString("\n\n"+s3MutedStyle.Render("Esc / Backspace Return   q Quit"))
		return b.String()
	}
	var b strings.Builder
	fmt.Fprintf(&b,"%s\n",s3TitleStyle.Render("S3 OBJECT BROWSER"))
	fmt.Fprintf(&b,"%s\n",s3MutedStyle.Render("Bucket: "+m.bucket+"   Prefix: /"+m.prefix))
	b.WriteString(s3MutedStyle.Render("↑/↓ Navigate   Enter Open folder / inspect object   Backspace Parent   q Quit")+"\n\n")
	if m.loading {b.WriteString("Loading...\n")} else if m.err!="" {fmt.Fprintf(&b,"Error: %s\n",m.err)} else if len(m.entries)==0 {b.WriteString("No objects or folders at this prefix.\n")} else {
		visible:=m.height-6;if visible<1 {visible=len(m.entries)}
		start:=0;if m.selected>=visible {start=m.selected-visible+1};end:=min(len(m.entries),start+visible)
		for i:=start;i<end;i++ {e:=m.entries[i];line:=e.Name;if e.Prefix {line="📁 "+line} else {line=fmt.Sprintf("📄 %-55s %10d bytes",line,e.Size)};if i==m.selected {b.WriteString(s3SelectedStyle.Render("› "+line))} else {b.WriteString("  "+line)};b.WriteByte('\n')}
	}
	return b.String()
}
