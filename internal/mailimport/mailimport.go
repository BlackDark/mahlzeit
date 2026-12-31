// Package mailimport polls a dedicated IMAP mailbox and imports receipt
// attachments from allowed senders. Each processed mail is moved to a folder
// (or deleted), so it is handled once.
package mailimport

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message"
	_ "github.com/emersion/go-message/charset" // decode non-UTF-8 headers
	"github.com/emersion/go-message/mail"

	"github.com/blackdark/mahlzeit/internal/app"
)

// Config configures the mailbox.
type Config struct {
	Host            string
	Port            int
	Username        string
	Password        string
	Folder          string
	ProcessedFolder string
	Delete          bool // delete processed mails instead of moving them
	AllowedSenders  []string
	Interval        time.Duration
}

// target is the part of the app the importer needs.
type target interface {
	MailFileImported(ctx context.Context, u *app.User, messageID string, data []byte) (bool, error)
	Import(ctx context.Context, u *app.User, source, filename string, data []byte, opts app.ImportOptions) (*app.Receipt, error)
	Record(ctx context.Context, u *app.User, e app.LogEntry)
}

// Attachment is a receipt file found in a mail.
type Attachment struct {
	Filename string
	Data     []byte
}

// Mail is a parsed message.
type Mail struct {
	MessageID   string
	From        string
	Subject     string
	Attachments []Attachment
	Unreadable  error // why parts are missing from Attachments, nil when none are
}

// Run polls until ctx ends.
func Run(ctx context.Context, cfg Config, a *app.App, log *slog.Logger) {
	a.UpdateMailStatus(func(s *app.MailStatus) {
		s.Enabled = true
		s.Mailbox = fmt.Sprintf("%s@%s/%s", cfg.Username, cfg.Host, cfg.Folder)
	})
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()
	for {
		n, err := poll(ctx, cfg, a, log)
		a.UpdateMailStatus(func(s *app.MailStatus) {
			s.LastRun = time.Now().UTC().Format(time.RFC3339)
			s.Imported += n
			s.LastError = ""
			if err != nil {
				s.LastError = err.Error()
			}
		})
		if err != nil && ctx.Err() == nil {
			log.Warn("mail import failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// poll processes the unread mails once and returns the receipts imported.
func poll(ctx context.Context, cfg Config, a *app.App, log *slog.Logger) (int, error) {
	u, err := a.Account(ctx)
	if errors.Is(err, app.ErrNotFound) {
		return 0, nil // no account yet
	}
	if err != nil {
		return 0, err
	}
	c, err := imapclient.DialTLS(fmt.Sprintf("%s:%d", cfg.Host, cfg.Port), nil)
	if err != nil {
		return 0, fmt.Errorf("connect: %w", err)
	}
	defer c.Close()
	if err := c.Login(cfg.Username, cfg.Password).Wait(); err != nil {
		return 0, fmt.Errorf("login: %w", err)
	}
	defer c.Logout()
	return importUnread(ctx, c, cfg, a, u, log)
}

func importUnread(ctx context.Context, c *imapclient.Client, cfg Config, a target, u *app.User, log *slog.Logger) (int, error) {
	if _, err := c.Select(cfg.Folder, nil).Wait(); err != nil {
		return 0, fmt.Errorf("select %s: %w", cfg.Folder, err)
	}
	found, err := c.UIDSearch(&imap.SearchCriteria{NotFlag: []imap.Flag{imap.FlagSeen}}, nil).Wait()
	if err != nil {
		return 0, fmt.Errorf("search: %w", err)
	}
	if !cfg.Delete && len(found.AllUIDs()) > 0 {
		// Fails when the folder exists, which is fine.
		_ = c.Create(cfg.ProcessedFolder, nil).Wait()
	}
	imported := 0
	for _, uid := range found.AllUIDs() {
		if ctx.Err() != nil {
			return imported, nil
		}
		set := imap.UIDSetNum(uid)
		section := &imap.FetchItemBodySection{Peek: true}
		msgs, err := c.Fetch(set, &imap.FetchOptions{BodySection: []*imap.FetchItemBodySection{section}}).Collect()
		if err != nil {
			return imported, fmt.Errorf("fetch: %w", err)
		}
		if len(msgs) == 0 {
			return imported, fmt.Errorf("fetch: the server returned no mail for UID %d", uid)
		}
		m := Parse(msgs[0].FindBodySection(section))
		n, err := importMail(ctx, a, u, cfg, m, log)
		imported += n
		if err != nil {
			return imported, fmt.Errorf("import: %w", err)
		}
		if err := finish(c, set, cfg, mayMissReceipt(cfg, m)); err != nil {
			return imported, err
		}
	}
	if n := len(found.AllUIDs()); n > 0 {
		log.Info("mail import run", "mails", n, "imported", imported)
	}
	return imported, nil
}

// importMail imports the attachments of an allowed sender and returns how
// many receipts were created. Rejected files are logged and the mail still
// counts as processed; any other error means it must stay for the next run.
func importMail(ctx context.Context, a target, u *app.User, cfg Config, m *Mail, log *slog.Logger) (int, error) {
	log.Info("mail import: mail", "attachments", len(m.Attachments))
	if m.Unreadable != nil && m.From == "" {
		recordUnreadable(ctx, a, u, m, log)
		return 0, nil
	}
	if !Allowed(cfg.AllowedSenders, m.From) {
		log.Info("mail import: sender not allowed", "from", m.From)
		a.Record(ctx, u, app.LogEntry{Source: "mail", Filename: m.Subject, Outcome: "rejected", Message: "sender not allowed: " + m.From})
		return 0, nil
	}
	n := 0
	for _, att := range m.Attachments {
		done, err := a.MailFileImported(ctx, u, m.MessageID, att.Data)
		if err != nil {
			return n, err
		}
		if done {
			continue
		}
		note := m.Subject
		if r := []rune(note); len(r) > app.MaxReceiptNote {
			note = string(r[:app.MaxReceiptNote])
		}
		_, err = a.Import(ctx, u, "mail", att.Filename, att.Data, app.ImportOptions{
			ReceiptInput: app.ReceiptInput{Note: note},
			Mail:         &app.MailMeta{MessageID: m.MessageID, From: m.From},
		})
		if ctx.Err() != nil {
			// A cancelled import reports the file as unreadable.
			return n, ctx.Err()
		}
		if _, rejected := errors.AsType[*app.Error](err); rejected {
			log.Warn("mail import: attachment rejected", "file", att.Filename, "err", err)
			continue
		}
		if err != nil {
			return n, err
		}
		n++
	}
	if m.Unreadable != nil {
		recordUnreadable(ctx, a, u, m, log)
	}
	return n, nil
}

// mayMissReceipt reports whether the mail has an unreadable part and is not
// known to come from a sender outside the allowlist.
func mayMissReceipt(cfg Config, m *Mail) bool {
	return m.Unreadable != nil && (m.From == "" || Allowed(cfg.AllowedSenders, m.From))
}

func recordUnreadable(ctx context.Context, a target, u *app.User, m *Mail, log *slog.Logger) {
	log.Warn("mail import: unreadable mail", "err", m.Unreadable)
	a.Record(ctx, u, app.LogEntry{Source: "mail", Filename: m.Subject, Outcome: "rejected", Code: "mail.unreadable", Message: "part of the mail could not be read; the mail is kept in the mailbox"})
}

// finish marks the mail read and moves or deletes it. With keep, a mail that
// would be deleted stays in its folder instead.
func finish(c *imapclient.Client, set imap.UIDSet, cfg Config, keep bool) error {
	flags := []imap.Flag{imap.FlagSeen}
	if cfg.Delete && !keep {
		flags = append(flags, imap.FlagDeleted)
	}
	if err := c.Store(set, &imap.StoreFlags{Op: imap.StoreFlagsAdd, Flags: flags, Silent: true}, nil).Close(); err != nil {
		return fmt.Errorf("store flags: %w", err)
	}
	if cfg.Delete && keep {
		return nil
	}
	if cfg.Delete {
		return c.UIDExpunge(set).Close()
	}
	if _, err := c.Move(set, cfg.ProcessedFolder).Wait(); err != nil {
		return fmt.Errorf("move to %s: %w", cfg.ProcessedFolder, err)
	}
	return nil
}

// Allowed reports whether from is on the allowlist (case-insensitive).
func Allowed(allowed []string, from string) bool {
	return from != "" && slices.ContainsFunc(allowed, func(s string) bool { return strings.EqualFold(strings.TrimSpace(s), from) })
}

var receiptTypes = map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "application/pdf": ".pdf"}

// Parse reads sender, subject and receipt attachments (JPEG, PNG, PDF) of
// a raw message. Inline images count too: phones often send photos inline.
// It skips a part it cannot read and reports that in Mail.Unreadable.
func Parse(raw []byte) *Mail {
	m := &Mail{}
	e, err := message.Read(bytes.NewReader(raw))
	if e == nil {
		m.Unreadable = err
		return m
	}
	r := mail.NewReader(e)
	m.MessageID, _ = r.Header.MessageID()
	m.Subject, _ = r.Header.Subject()
	from, fromErr := r.Header.AddressList("From")
	if len(from) > 0 {
		m.From = strings.ToLower(from[0].Address)
	}
	m.Unreadable = fromErr
	if message.IsUnknownEncoding(err) {
		m.Unreadable = err
		return m
	}
	for {
		p, err := r.NextPart()
		if err == io.EOF {
			return m
		}
		if message.IsUnknownEncoding(err) {
			m.Unreadable = err
			continue
		}
		// An unknown charset only affects text; the part is still returned.
		if p == nil {
			m.Unreadable = err
			return m
		}
		name, ext := receiptFile(p)
		if ext == "" {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(p.Body, 30<<20))
		if err != nil {
			m.Unreadable = err
			continue
		}
		if name == "" {
			name = fmt.Sprintf("mail-%d%s", len(m.Attachments)+1, ext)
		}
		m.Attachments = append(m.Attachments, Attachment{Filename: name, Data: data})
	}
}

// receiptFile returns the file name of a part and the extension of its
// receipt type, which is empty when the part is not a receipt file.
func receiptFile(p *mail.Part) (name, ext string) {
	var ctype string
	switch h := p.Header.(type) {
	case *mail.AttachmentHeader:
		name, _ = h.Filename()
		ctype, _, _ = h.ContentType()
	case *mail.InlineHeader:
		ctype, _, _ = h.ContentType()
		if _, params, err := h.ContentDisposition(); err == nil {
			name = params["filename"]
		}
	}
	ctype = strings.ToLower(ctype)
	if ctype == "application/octet-stream" {
		ctype = mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
	}
	return name, receiptTypes[ctype]
}
