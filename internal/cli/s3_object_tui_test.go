package cli

import "testing"

func TestIsS3TextContentType(t *testing.T) {
	tests := []struct {
		contentType string
		want bool
	}{
		{"text/plain", true},
		{"text/csv; charset=utf-8", true},
		{"application/json", true},
		{"application/problem+json", true},
		{"application/xml", true},
		{"application/octet-stream", false},
		{"image/png", false},
		{"application/pdf", false},
		{"", false},
	}
	for _, tt := range tests {
		if got := isS3TextContentType(tt.contentType); got != tt.want {
			t.Errorf("isS3TextContentType(%q) = %t, want %t", tt.contentType, got, tt.want)
		}
	}
}
