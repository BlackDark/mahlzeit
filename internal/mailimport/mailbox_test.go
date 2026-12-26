package mailimport

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"

	"github.com/blackdark/mahlzeit/internal/app"
)

func mailbox(t *testing.T, raw string) *imapclient.Client {
	t.Helper()
	user := imapmemserver.NewUser("test", "test-password")
	if err := user.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	backend := imapmemserver.New()
	backend.AddUser(user)
	server := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return backend.NewSession(), nil, nil
		},
		Caps:         imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapUIDPlus: {}, imap.CapMove: {}},
		InsecureAuth: true,
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.Serve(ln) }()
	t.Cleanup(func() { _ = server.Close() })
	c, err := imapclient.DialInsecure(ln.Addr().String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	if err := c.Login("test", "test-password").Wait(); err != nil {
		t.Fatal(err)
	}
	add := c.Append("INBOX", int64(len(raw)), nil)
	if _, err := io.WriteString(add, raw); err != nil {
		t.Fatal(err)
	}
	if err := add.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := add.Wait(); err != nil {
		t.Fatal(err)
	}
	return c
}

func mailsIn(t *testing.T, c *imapclient.Client, folder string) uint32 {
	t.Helper()
	status, err := c.Status(folder, &imap.StatusOptions{NumMessages: true}).Wait()
	if err != nil {
		return 0 // the folder was not created
	}
	return *status.NumMessages
}

func TestImportUnreadKeepsUnreadableMail(t *testing.T) {
	truncated := strings.Replace(sample, "--b1--\r\n", "", 1)
	tests := map[string]struct {
		raw                        string
		delete                     bool
		imported, inbox, processed int
		outcome                    string
	}{
		"readable, delete":                       {sample, true, 2, 0, 0, ""},
		"truncated, delete":                      {truncated, true, 2, 1, 0, "mail.unreadable"},
		"truncated, move":                        {truncated, false, 2, 0, 1, "mail.unreadable"},
		"unknown encoding, delete":               {"From: max@example.com\r\nContent-Type: image/jpeg\r\nContent-Transfer-Encoding: x-unknown\r\n\r\nabc", true, 0, 1, 0, "mail.unreadable"},
		"unknown encoding, other sender, delete": {"From: eve@example.com\r\nContent-Type: image/jpeg\r\nContent-Transfer-Encoding: x-unknown\r\n\r\nabc", true, 0, 0, 0, "sender not allowed: eve@example.com"},
		"unreadable sender, delete":              {strings.Replace(sample, "Max@Example.com", "max@@", 1), true, 0, 1, 0, "mail.unreadable"},
		"truncated, other sender, delete":        {strings.Replace(truncated, "Max@Example.com", "eve@example.com", 1), true, 0, 0, 0, "sender not allowed: eve@example.com"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			c := mailbox(t, tt.raw)
			f := &fakeApp{}
			cfg := Config{Folder: "INBOX", ProcessedFolder: "Processed", Delete: tt.delete, AllowedSenders: []string{"max@example.com"}}
			log := slog.New(slog.NewTextHandler(io.Discard, nil))
			n, err := importUnread(context.Background(), c, cfg, f, &app.User{}, log)
			if err != nil || n != tt.imported {
				t.Fatalf("imported %d: %v", n, err)
			}
			if n, err := importUnread(context.Background(), c, cfg, f, &app.User{}, log); err != nil || n != 0 {
				t.Fatalf("second run imported %d: %v", n, err)
			}
			if in, done := mailsIn(t, c, "INBOX"), mailsIn(t, c, "Processed"); int(in) != tt.inbox || int(done) != tt.processed {
				t.Fatalf("inbox %d, processed %d", in, done)
			}
			var outcomes []string
			for _, e := range f.recorded {
				if e.Code != "" {
					outcomes = append(outcomes, e.Code)
				} else {
					outcomes = append(outcomes, e.Message)
				}
			}
			if got := strings.Join(outcomes, ","); got != tt.outcome {
				t.Fatalf("import log %q", got)
			}
		})
	}
}
