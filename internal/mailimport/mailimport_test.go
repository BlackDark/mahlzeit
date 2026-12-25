package mailimport

import (
	"slices"
	"strings"
	"testing"
)

const sample = "From: Max <Max@Example.com>\r\n" +
	"To: belege@example.com\r\n" +
	"Subject: Mittag\r\n" +
	"Message-ID: <abc@example.com>\r\n" +
	"MIME-Version: 1.0\r\n" +
	"Content-Type: multipart/mixed; boundary=b1\r\n\r\n" +
	"--b1\r\nContent-Type: text/plain\r\n\r\nhallo\r\n" +
	"--b1\r\nContent-Type: image/jpeg\r\nContent-Disposition: inline; filename=\"IMG_1.jpg\"\r\nContent-Transfer-Encoding: base64\r\n\r\n/9j/4AAQ\r\n" +
	"--b1\r\nContent-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=\"bon.pdf\"\r\nContent-Transfer-Encoding: base64\r\n\r\nJVBERi0x\r\n" +
	"--b1\r\nContent-Type: application/zip\r\nContent-Disposition: attachment; filename=\"x.zip\"\r\n\r\nPK\r\n" +
	"--b1--\r\n"

func TestParse(t *testing.T) {
	m := Parse([]byte(sample))
	if m.Unreadable != nil {
		t.Fatal(m.Unreadable)
	}
	if m.From != "max@example.com" || m.Subject != "Mittag" || m.MessageID != "abc@example.com" {
		t.Fatalf("header: %+v", m)
	}
	if len(m.Attachments) != 2 || m.Attachments[0].Filename != "IMG_1.jpg" || m.Attachments[1].Filename != "bon.pdf" || !strings.HasPrefix(string(m.Attachments[1].Data), "%PDF-1") {
		t.Fatalf("attachments: %+v", m.Attachments)
	}
}

func TestParseKeepsReadableAttachments(t *testing.T) {
	const jpeg = "Content-Disposition: inline; filename=\"IMG_1.jpg\"\r\nContent-Transfer-Encoding: base64\r\n\r\n"
	tests := map[string]struct {
		raw        string
		names      []string
		unreadable bool
	}{
		"unknown text charset":     {strings.Replace(sample, "text/plain", "text/plain; charset=x-unknown", 1), []string{"IMG_1.jpg", "bon.pdf"}, false},
		"unknown text encoding":    {strings.Replace(sample, "text/plain", "text/plain\r\nContent-Transfer-Encoding: x-unknown", 1), []string{"IMG_1.jpg", "bon.pdf"}, true},
		"damaged attachment":       {strings.Replace(sample, jpeg, jpeg+"!!", 1), []string{"bon.pdf"}, true},
		"missing closing boundary": {strings.Replace(sample, "--b1--\r\n", "", 1), []string{"IMG_1.jpg", "bon.pdf"}, true},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if tt.raw == sample {
				t.Fatal("sample not changed")
			}
			m := Parse([]byte(tt.raw))
			var names []string
			for _, a := range m.Attachments {
				names = append(names, a.Filename)
			}
			if !slices.Equal(names, tt.names) || (m.Unreadable != nil) != tt.unreadable || m.From != "max@example.com" {
				t.Fatalf("from %q, attachments %v, unreadable %v", m.From, names, m.Unreadable)
			}
		})
	}
}

func TestAllowed(t *testing.T) {
	list := []string{"Max@Example.com", " other@example.com"}
	if !Allowed(list, "max@example.com") || !Allowed(list, "other@example.com") || Allowed(list, "eve@example.com") || Allowed(list, "") {
		t.Fatal("allowlist")
	}
}
