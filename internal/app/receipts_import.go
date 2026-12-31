package app

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"image"
	_ "image/jpeg" // decode configs for pixel limits
	_ "image/png"
	"path/filepath"
	"strings"
)

// MailMeta identifies a receipt imported from a mail.
type MailMeta struct {
	MessageID string
	From      string
}

// DetectType returns the receipt type of a file by its content, as the
// import sees it.
func DetectType(b []byte) (mime string, ok bool) {
	mime, _, ok = detect(b)
	return mime, ok
}

// detect validates a file by content and returns its MIME type and extension.
func detect(b []byte) (string, string, bool) {
	switch {
	case bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF}):
		return "image/jpeg", ".jpg", true
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png", ".png", true
	case bytes.HasPrefix(b, []byte("%PDF-")):
		return "application/pdf", ".pdf", true
	}
	return "", "", false
}

// ImportOptions carries optional metadata, prefilled fields and extraction
// controls for Import.
type ImportOptions struct {
	ReceiptInput
	SkipExtraction bool
	Mail           *MailMeta
	Via            string
}

// Import stores an original receipt file (image or PDF; JSON data goes
// through ImportData) as pending and queues extraction unless skipped.
func (a *App) Import(ctx context.Context, u *User, source, filename string, data []byte, opts ImportOptions) (*Receipt, error) {
	r, err := a.importFile(ctx, u, source, filename, data, opts)
	a.recordImport(ctx, u, source, filename, r, err)
	return r, err
}

// preparedFile is a validated receipt file with its rendered preview.
type preparedFile struct {
	mime, ext string
	pages     int
	preview   []byte
}

func (a *App) prepareFile(ctx context.Context, data []byte) (*preparedFile, error) {
	if int64(len(data)) > a.Cfg.MaxUploadBytes {
		return nil, Invalid("upload.too_large", "file exceeds the size limit", "limitMb", fmt.Sprint(a.Cfg.MaxUploadBytes>>20))
	}
	mime, ext, ok := detect(data)
	if !ok {
		return nil, Invalid("upload.unsupported", "only JPEG, PNG and PDF files are supported")
	}
	pages := 1
	if mime == "application/pdf" {
		if bytes.Contains(data, []byte("/Encrypt")) {
			return nil, Invalid("upload.pdf_encrypted", "encrypted PDFs are not supported")
		}
		n, err := a.Typst.PDFInfo(ctx, data)
		if err != nil {
			return nil, Invalid("upload.pdf_invalid", "the PDF could not be read")
		}
		if n > a.Cfg.MaxPDFPages {
			return nil, Invalid("upload.too_many_pages", "the PDF has too many pages", "limit", fmt.Sprint(a.Cfg.MaxPDFPages))
		}
		pages = n
	} else {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return nil, Invalid("upload.image_invalid", "the image could not be read")
		}
		if int64(cfg.Width)*int64(cfg.Height) > a.Cfg.MaxPixels {
			return nil, Invalid("upload.too_many_pixels", "the image resolution is too large")
		}
	}
	// Rendering the preview validates the whole file the way the report will
	// read it, and drops EXIF data such as GPS positions.
	png, err := a.Typst.Preview(ctx, data, ext, 600)
	if err != nil {
		return nil, Invalid("upload.unreadable", "the file could not be read; please upload a valid JPEG, PNG or PDF")
	}
	return &preparedFile{mime: mime, ext: ext, pages: pages, preview: png}, nil
}

func (a *App) importFile(ctx context.Context, u *User, source, filename string, data []byte, opts ImportOptions) (*Receipt, error) {
	fields, err := opts.ReceiptInput.validate()
	if err != nil {
		return nil, err
	}
	f, err := a.prepareFile(ctx, data)
	if err != nil {
		return nil, err
	}
	key, sum, size, err := a.Files.Put("files", f.ext, bytes.NewReader(data), a.Cfg.MaxUploadBytes)
	if err != nil {
		return nil, err
	}
	previewKey, _, _, err := a.Files.Put("files", ".png", bytes.NewReader(f.preview), 1<<26)
	if err != nil {
		a.Files.Remove(key)
		return nil, err
	}
	skip := opts.SkipExtraction || (fields.Date != "" && fields.Total > 0)
	extraction := "off"
	if a.Extractor != nil && !skip {
		extraction = "pending"
	}
	mail := opts.Mail
	if mail == nil {
		mail = &MailMeta{}
	}
	name := sanitizeName(filename, f.ext)
	var id int64
	err = a.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO receipts(employee_id, source, sha256, filename, mime, size, pages, storage_key, preview_key, date, total, meal_price, merchant, note, extraction, mail_message_id, mail_from, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			u.EmployeeID, source, sum, name, f.mime, size, f.pages, key, previewKey,
			nullable(fields.Date), nullable(fields.Total), nullable(fields.MealPrice), fields.Merchant, fields.Note,
			extraction, mail.MessageID, mail.From, a.stamp())
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		auditData := map[string]any{"source": source, "sha256": sum, "size": size, "filename": name}
		if opts.Via != "" {
			auditData["via"] = opts.Via
		}
		if opts.SkipExtraction {
			auditData["skipExtraction"] = true
		}
		if fields != (ReceiptInput{}) && (opts.Via != "" || fields.Date != "" || fields.Total != 0 || fields.MealPrice != 0 || fields.Merchant != "") {
			auditData["prefilled"] = fields
		}
		return a.audit(ctx, tx, u.ID, "receipt", id, "import", "", auditData)
	})
	if err != nil {
		a.Files.Remove(key)
		a.Files.Remove(previewKey)
		return nil, err
	}
	a.Log.Info("receipt imported", "receipt", id, "source", source, "file", name, "mime", f.mime, "bytes", size, "pages", f.pages)
	if extraction == "pending" {
		a.wakeExtraction()
	}
	return a.GetReceipt(ctx, u, id)
}

func sanitizeName(name, ext string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, name)
	if name == "" || name == "." {
		name = "beleg" + ext
	}
	r := []rune(name)
	return string(r[:min(len(r), 120)])
}
