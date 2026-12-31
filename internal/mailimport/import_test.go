package mailimport

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/blackdark/mahlzeit/internal/app"
)

// fakeApp stores imports by content; failing contents return their error.
type fakeApp struct {
	stored    []string
	notes     []string
	lookupErr error
	importErr map[string]error
	onImport  func()
	recorded  []app.LogEntry
}

func (f *fakeApp) MailFileImported(_ context.Context, _ *app.User, _ string, data []byte) (bool, error) {
	return slices.Contains(f.stored, string(data)), f.lookupErr
}

func (f *fakeApp) Import(_ context.Context, _ *app.User, _, _ string, data []byte, opts app.ImportOptions) (*app.Receipt, error) {
	if f.onImport != nil {
		f.onImport()
	}
	if err := f.importErr[string(data)]; err != nil {
		return nil, err
	}
	f.stored = append(f.stored, string(data))
	f.notes = append(f.notes, opts.Note)
	return &app.Receipt{}, nil
}

func (f *fakeApp) Record(_ context.Context, _ *app.User, e app.LogEntry) {
	f.recorded = append(f.recorded, e)
}

func runImport(ctx context.Context, f *fakeApp) (int, error) {
	m := &Mail{MessageID: "m1", From: "max@example.com", Attachments: []Attachment{{Data: []byte("a")}, {Data: []byte("b")}}}
	return importMail(ctx, f, &app.User{}, Config{AllowedSenders: []string{m.From}}, m, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestImportMailKeepsMailWhenStorageFails(t *testing.T) {
	broken := errors.New("disk full")
	ctx := context.Background()
	if _, err := runImport(ctx, &fakeApp{lookupErr: broken}); !errors.Is(err, broken) {
		t.Fatalf("failed lookup: %v", err)
	}
	f := &fakeApp{importErr: map[string]error{"b": broken}}
	if n, err := runImport(ctx, f); n != 1 || !errors.Is(err, broken) {
		t.Fatalf("failed import: %d %v", n, err)
	}
	// The next run adds only the attachment that was missing.
	f.importErr = nil
	if n, err := runImport(ctx, f); n != 1 || err != nil || !slices.Equal(f.stored, []string{"a", "b"}) {
		t.Fatalf("retry: %d %v %v", n, err, f.stored)
	}
}

func TestImportMailSkipsRejectedAttachment(t *testing.T) {
	f := &fakeApp{importErr: map[string]error{"a": app.Invalid("upload.unreadable", "unreadable")}}
	if n, err := runImport(context.Background(), f); n != 1 || err != nil || !slices.Equal(f.stored, []string{"b"}) {
		t.Fatalf("import: %d %v %v", n, err, f.stored)
	}
}

func TestImportMailKeepsMailOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	f := &fakeApp{onImport: cancel, importErr: map[string]error{"a": app.Invalid("upload.unreadable", "unreadable")}}
	if _, err := runImport(ctx, f); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled import: %v", err)
	}
}

func TestImportMailTruncatesLongSubject(t *testing.T) {
	f := &fakeApp{}
	m := &Mail{
		MessageID:   "m2",
		From:        "max@example.com",
		Subject:     strings.Repeat("ü", app.MaxReceiptNote+50),
		Attachments: []Attachment{{Data: []byte("a")}},
	}
	if n, err := importMail(context.Background(), f, &app.User{}, Config{AllowedSenders: []string{m.From}}, m, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil || n != 1 {
		t.Fatalf("importMail: %d %v", n, err)
	}
	if len(f.notes) != 1 || utf8.RuneCountInString(f.notes[0]) != app.MaxReceiptNote {
		t.Fatalf("note rune len = %d, want %d", utf8.RuneCountInString(f.notes[0]), app.MaxReceiptNote)
	}
}
