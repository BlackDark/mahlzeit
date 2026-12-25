package app

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/blackdark/mahlzeit/internal/money"
)

// Extraction is what the reader found on a receipt. Uncertain lists the
// fields it was not sure about.
type Extraction struct {
	Date          string      `json:"date,omitempty"`
	Total         money.Cents `json:"total,omitempty"`
	MealPrice     money.Cents `json:"mealPrice,omitempty" doc:"price of the meal among the receipt's items"`
	ExcludedItems []string    `json:"excludedItems,omitempty" doc:"items left out of the meal price, name and price"`
	Merchant      string      `json:"merchant,omitempty"`
	Uncertain     []string    `json:"uncertain,omitempty" doc:"date, total, mealPrice, merchant"`
	Error         string      `json:"error,omitempty"`
}

// Receipt is an imported receipt (Beleg).
type Receipt struct {
	ID         int64       `json:"id"`
	Status     string      `json:"status" enum:"pending,checked"`
	Source     string      `json:"source" enum:"upload,mail,folder,data"`
	Number     string      `json:"number"`
	Archived   bool        `json:"archived" doc:"included in an archived report, including previous versions"`
	Filename   string      `json:"filename"`
	Mime       string      `json:"mime"`
	Pages      int         `json:"pages"`
	Date       string      `json:"date"`
	Total      money.Cents `json:"total"`
	MealPrice  money.Cents `json:"mealPrice" doc:"the part of the total that counts; 0 when the whole receipt is the meal"`
	Merchant   string      `json:"merchant"`
	Note       string      `json:"note"`
	MailFrom   string      `json:"mailFrom"`
	Extraction string      `json:"extraction" enum:"off,queued,processing,done,failed"`
	Extracted  Extraction  `json:"extracted"`
	CreatedAt  string      `json:"createdAt"`
	CheckedAt  string      `json:"checkedAt"`
	Warnings   []string    `json:"warnings" doc:"duplicate, date_missing, total_missing, month_closed, future_date"`
}

// ReceiptInput is what the employee confirms or corrects.
type ReceiptInput struct {
	Date      string      `json:"date" doc:"YYYY-MM-DD or empty" maxLength:"10"`
	Total     money.Cents `json:"total" minimum:"0" maximum:"100000" doc:"cents; 0 when unknown"`
	MealPrice money.Cents `json:"mealPrice,omitempty" minimum:"0" maximum:"100000" doc:"cents; the part of the total that is the meal, 0 for the whole receipt"`
	Merchant  string      `json:"merchant" maxLength:"200"`
	Note      string      `json:"note" maxLength:"500"`
}

func (in ReceiptInput) validMealPrice() error {
	if in.MealPrice > in.Total {
		return Invalid("receipt.meal_price", "the meal price must not exceed the receipt total")
	}
	return nil
}

func validDate(s string) error {
	if _, err := time.Parse(time.DateOnly, s); err != nil {
		return Invalid("receipt.date_invalid", "the date must be YYYY-MM-DD")
	}
	return nil
}

// monthOpen fails when month (YYYY-MM) is closed or paid.
func monthOpen(ctx context.Context, tx *sql.Tx, employeeID int64, month string) error {
	var status string
	err := tx.QueryRowContext(ctx, `SELECT status FROM months WHERE employee_id = ? AND month = ?`, employeeID, month).Scan(&status)
	if err == sql.ErrNoRows || status == "open" {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrMonthClosed
}

// editable loads a receipt for change; a checked receipt of a closed month
// is frozen, and so is a target date in a closed month once checked.
func editable(ctx context.Context, tx *sql.Tx, u *User, id int64) (status, date string, err error) {
	var d sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT status, date FROM receipts WHERE id = ? AND employee_id = ?`, id, u.EmployeeID).Scan(&status, &d); err != nil {
		return "", "", notFound(err)
	}
	if status == "checked" && d.Valid {
		if err := monthOpen(ctx, tx, u.EmployeeID, d.String[:7]); err != nil {
			return "", "", err
		}
	}
	return status, d.String, nil
}

func nullable[T comparable](v T) any {
	var zero T
	if v == zero {
		return nil
	}
	return v
}

// UpdateReceipt saves the employee's corrections without changing the status.
func (a *App) UpdateReceipt(ctx context.Context, u *User, id int64, in ReceiptInput) (*Receipt, error) {
	if in.Date != "" {
		if err := validDate(in.Date); err != nil {
			return nil, err
		}
	}
	if err := in.validMealPrice(); err != nil {
		return nil, err
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		status, _, err := editable(ctx, tx, u, id)
		if err != nil {
			return err
		}
		if status == "checked" {
			if in.Date == "" || in.Total <= 0 {
				return Invalid("receipt.incomplete", "a checked receipt needs date and total")
			}
			if err := monthOpen(ctx, tx, u.EmployeeID, in.Date[:7]); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE receipts SET date = ?, total = ?, meal_price = ?, merchant = ?, note = ? WHERE id = ?`,
			nullable(in.Date), nullable(in.Total), nullable(in.MealPrice), strings.TrimSpace(in.Merchant), strings.TrimSpace(in.Note), id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, "receipt", id, "update", "", in)
	})
	if err != nil {
		return nil, err
	}
	return a.GetReceipt(ctx, u, id)
}

// CheckReceipt saves the confirmed values and marks the receipt checked.
// The first check assigns a permanent number B-<year>-<seq>.
func (a *App) CheckReceipt(ctx context.Context, u *User, id int64, in ReceiptInput) (*Receipt, error) {
	if in.Date == "" || in.Total <= 0 {
		return nil, Invalid("receipt.incomplete", "date and total are required")
	}
	if err := validDate(in.Date); err != nil {
		return nil, err
	}
	if err := in.validMealPrice(); err != nil {
		return nil, err
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		if _, _, err := editable(ctx, tx, u, id); err != nil {
			return err
		}
		if err := monthOpen(ctx, tx, u.EmployeeID, in.Date[:7]); err != nil {
			return err
		}
		var number sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT number FROM receipts WHERE id = ?`, id).Scan(&number); err != nil {
			return err
		}
		if !number.Valid {
			year := a.localNow().Year()
			var seq int
			if err := tx.QueryRowContext(ctx, `INSERT INTO receipt_sequences(employee_id, year, last_seq) VALUES (?, ?, 1)
                ON CONFLICT(employee_id, year) DO UPDATE SET last_seq = last_seq + 1 RETURNING last_seq`, u.EmployeeID, year).Scan(&seq); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `UPDATE receipts SET number = ?, number_year = ?, number_seq = ? WHERE id = ?`, fmt.Sprintf("B-%d-%04d", year, seq), year, seq, id); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE receipts SET status = 'checked', date = ?, total = ?, meal_price = ?, merchant = ?, note = ?, checked_at = ? WHERE id = ?`,
			in.Date, in.Total, nullable(in.MealPrice), strings.TrimSpace(in.Merchant), strings.TrimSpace(in.Note), a.stamp(), id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, "receipt", id, "check", "", in)
	})
	if err != nil {
		return nil, err
	}
	return a.GetReceipt(ctx, u, id)
}

// UncheckReceipt returns a checked receipt of an open month to pending.
func (a *App) UncheckReceipt(ctx context.Context, u *User, id int64) (*Receipt, error) {
	err := a.tx(ctx, func(tx *sql.Tx) error {
		if _, _, err := editable(ctx, tx, u, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE receipts SET status = 'pending', checked_at = NULL WHERE id = ?`, id); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, "receipt", id, "uncheck", "", nil)
	})
	if err != nil {
		return nil, err
	}
	return a.GetReceipt(ctx, u, id)
}

// GetReceipt loads one owned receipt.
func (a *App) GetReceipt(ctx context.Context, u *User, id int64) (*Receipt, error) {
	list, err := a.loadReceipts(ctx, u.EmployeeID, "r.id = ?", id)
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, ErrNotFound
	}
	return list[0], nil
}

// ReceiptFilter narrows ListReceipts; every set field must match (AND).
type ReceiptFilter struct {
	Month      string // YYYY-MM; only receipts dated in that month
	Undated    bool   // only receipts without a date, of any month; Month is ignored
	Status     string // pending or checked
	Extraction string // off, done, failed, or active (queued or processing)
	Source     string // upload, mail, folder or data
	Warnings   bool   // only receipts with at least one warning
}

// ListReceipts lists the receipts matching the filter. Reading status and
// warnings are derived values, so they are matched after loading.
func (a *App) ListReceipts(ctx context.Context, u *User, f ReceiptFilter) ([]*Receipt, error) {
	where, args := "1 = 1", []any{}
	if f.Undated {
		where = "r.date IS NULL"
	} else if f.Month != "" {
		if err := validMonth(f.Month); err != nil {
			return nil, err
		}
		where, args = "r.date LIKE ?", append(args, f.Month+"-%")
	}
	if f.Status != "" {
		where, args = where+" AND r.status = ?", append(args, f.Status)
	}
	if f.Source != "" {
		where, args = where+" AND r.source = ?", append(args, f.Source)
	}
	list, err := a.loadReceipts(ctx, u.EmployeeID, where, args...)
	if err != nil || (f.Extraction == "" && !f.Warnings) {
		return list, err
	}
	out := list[:0]
	for _, r := range list {
		if f.Extraction != "" && !extractionMatches(r.Extraction, f.Extraction) {
			continue
		}
		if f.Warnings && len(r.Warnings) == 0 {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

func extractionMatches(state, want string) bool {
	if want == "active" {
		return state == "queued" || state == "processing"
	}
	return state == want
}

func (a *App) loadReceipts(ctx context.Context, employeeID int64, where string, args ...any) ([]*Receipt, error) {
	today := a.localNow().Format(time.DateOnly)
	return queryAll(ctx, a.DB, func(rows *sql.Rows) (*Receipt, error) {
		r := &Receipt{}
		var extracted string
		var dup, closed bool
		if err := rows.Scan(&r.ID, &r.Status, &r.Source, &r.Number, &r.Filename, &r.Mime, &r.Pages, &r.Date, &r.Total, &r.MealPrice, &r.Merchant, &r.Note, &r.MailFrom, &r.Extraction, &extracted, &r.CreatedAt, &r.CheckedAt, &r.Archived, &dup, &closed); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(extracted), &r.Extracted)
		r.Warnings = receiptWarnings(r, dup, closed, today)
		return r, nil
	}, `SELECT r.id, r.status, r.source, coalesce(r.number, ''), r.filename, r.mime, r.pages, coalesce(r.date, ''), coalesce(r.total, 0), coalesce(r.meal_price, 0), r.merchant, r.note, r.mail_from, CASE WHEN r.extraction = 'pending' THEN CASE WHEN r.extracting = 1 THEN 'processing' ELSE 'queued' END ELSE r.extraction END, r.extraction_json, r.created_at, coalesce(r.checked_at, ''), `+archivedReceiptSQL+`,
		EXISTS (SELECT 1 FROM receipts d WHERE d.employee_id = r.employee_id AND d.sha256 = r.sha256 AND d.id <> r.id),
		coalesce((SELECT m.status <> 'open' FROM months m WHERE m.employee_id = r.employee_id AND m.month = substr(r.date, 1, 7)), 0)
		FROM receipts r WHERE r.employee_id = ? AND `+where+` ORDER BY r.date IS NOT NULL, r.date DESC, r.id DESC`, append([]any{employeeID}, args...)...)
}

func receiptWarnings(r *Receipt, dup, closed bool, today string) []string {
	w := []string{}
	if dup {
		w = append(w, "duplicate")
	}
	if r.Date == "" {
		w = append(w, "date_missing")
	} else if r.Date > today {
		w = append(w, "future_date")
	}
	if r.Total == 0 {
		w = append(w, "total_missing")
	}
	if closed && r.Status == "pending" {
		w = append(w, "month_closed")
	}
	return w
}

// ReceiptFile returns an owned receipt's original or preview bytes.
func (a *App) ReceiptFile(ctx context.Context, u *User, id int64, preview bool) ([]byte, string, string, error) {
	var key, previewKey, mime, name string
	err := a.DB.QueryRowContext(ctx, `SELECT storage_key, preview_key, mime, filename FROM receipts WHERE id = ? AND employee_id = ?`, id, u.EmployeeID).Scan(&key, &previewKey, &mime, &name)
	if err != nil {
		return nil, "", "", notFound(err)
	}
	if preview {
		key, mime = previewKey, "image/png"
	}
	b, err := a.Files.Read(key)
	return b, mime, name, err
}

// MailFileImported reports whether an attachment of a mail was imported
// before, so a mail that is processed again only adds what is missing.
func (a *App) MailFileImported(ctx context.Context, u *User, messageID string, data []byte) (bool, error) {
	if messageID == "" {
		return false, nil
	}
	sum := sha256.Sum256(data)
	var n int
	err := a.DB.QueryRowContext(ctx, `SELECT count(*) FROM receipts WHERE employee_id = ? AND mail_message_id = ? AND sha256 = ?`, u.EmployeeID, messageID, hex.EncodeToString(sum[:])).Scan(&n)
	return n > 0, err
}
