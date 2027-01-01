package aliyun

import (
	"strings"
	"testing"

	esa "github.com/alibabacloud-go/esa-20240910/v2/client"
	"github.com/alibabacloud-go/tea/tea"
)

func testESACertificate(id, name, certType, commonName, san string) *esa.ListCertificatesResponseBodyResult {
	return &esa.ListCertificatesResponseBodyResult{
		Id:         tea.String(id),
		Name:       tea.String(name),
		Type:       tea.String(certType),
		CommonName: tea.String(commonName),
		SAN:        tea.String(san),
	}
}

func TestSelectUploadCertificate(t *testing.T) {
	tests := []struct {
		name         string
		certificates []*esa.ListCertificatesResponseBodyResult
		newDomains   []string
		wantID       string
		wantErr      string
	}{
		{
			name:         "same domains update",
			certificates: []*esa.ListCertificatesResponseBodyResult{testESACertificate("old-1", "old", "upload", "a.com", "a.com")},
			newDomains:   []string{"a.com"},
			wantID:       "old-1",
		},
		{
			name:         "new certificate contains old domains",
			certificates: []*esa.ListCertificatesResponseBodyResult{testESACertificate("old-1", "old", "upload", "a.com", "a.com")},
			newDomains:   []string{"a.com", "b.com"},
			wantID:       "old-1",
		},
		{
			name:         "new certificate has fewer domains",
			certificates: []*esa.ListCertificatesResponseBodyResult{testESACertificate("old-1", "old", "upload", "a.com", "a.com,b.com")},
			newDomains:   []string{"a.com"},
			wantErr:      "b.com",
		},
		{
			name:         "new certificate drops one old domain",
			certificates: []*esa.ListCertificatesResponseBodyResult{testESACertificate("old-1", "old", "upload", "a.com", "a.com,b.com")},
			newDomains:   []string{"a.com", "c.com"},
			wantErr:      "b.com",
		},
		{
			name:         "unrelated certificate",
			certificates: []*esa.ListCertificatesResponseBodyResult{testESACertificate("old-1", "old", "upload", "b.com", "b.com")},
			newDomains:   []string{"a.com"},
		},
		{
			name: "prefer exact domain set",
			certificates: []*esa.ListCertificatesResponseBodyResult{
				testESACertificate("old-1", "smaller", "upload", "a.com", "a.com"),
				testESACertificate("old-2", "same", "upload", "a.com", "a.com,b.com"),
			},
			newDomains: []string{"b.com", "a.com"},
			wantID:     "old-2",
		},
		{
			name: "ignore free and cas certificates",
			certificates: []*esa.ListCertificatesResponseBodyResult{
				testESACertificate("free-1", "free", "free", "a.com", "a.com"),
				testESACertificate("cas-1", "cas", "cas", "a.com", "a.com"),
			},
			newDomains: []string{"a.com"},
		},
		{
			name:         "wildcard new certificate covers old hostname",
			certificates: []*esa.ListCertificatesResponseBodyResult{testESACertificate("old-1", "old", "upload", "a.example.com", "a.example.com")},
			newDomains:   []string{"*.example.com"},
			wantID:       "old-1",
		},
		{
			name:         "wildcard old certificate cannot be replaced by fewer hostnames",
			certificates: []*esa.ListCertificatesResponseBodyResult{testESACertificate("old-1", "old", "upload", "*.example.com", "*.example.com")},
			newDomains:   []string{"a.example.com"},
			wantErr:      "*.example.com",
		},
		{
			name:         "SAN whitespace and common name are normalized",
			certificates: []*esa.ListCertificatesResponseBodyResult{testESACertificate("old-1", "old", "upload", "A.COM.", "a.com, www.a.com\n")},
			newDomains:   []string{"a.com", "www.a.com"},
			wantID:       "old-1",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := selectUploadCertificate(test.certificates, test.newDomains)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("expected error containing %q, got %v", test.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			gotID := ""
			if got != nil {
				gotID = tea.StringValue(got.Id)
			}
			if gotID != test.wantID {
				t.Fatalf("expected certificate ID %q, got %q", test.wantID, gotID)
			}
		})
	}
}

func TestDomainPatternCovers(t *testing.T) {
	tests := []struct {
		pattern string
		domain  string
		want    bool
	}{
		{"*.example.com", "a.example.com", true},
		{"*.example.com", "a.b.example.com", false},
		{"*.example.com", "example.com", false},
		{"*.example.com", "*.example.com", true},
		{"a.example.com", "a.example.com", true},
		{"a.example.com", "b.example.com", false},
	}
	for _, test := range tests {
		if got := domainPatternCovers(test.pattern, test.domain); got != test.want {
			t.Errorf("domainPatternCovers(%q, %q) = %v, want %v", test.pattern, test.domain, got, test.want)
		}
	}
}
