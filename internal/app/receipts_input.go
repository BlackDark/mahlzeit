package app

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/blackdark/mahlzeit/internal/money"
)

const (
	MaxReceiptTotal    money.Cents = 100000
	MaxReceiptMerchant             = 200
	MaxReceiptNote                 = 500
)

// ReceiptInput is what the employee confirms or corrects.
type ReceiptInput struct {
	Date      string      `json:"date" doc:"YYYY-MM-DD or empty" maxLength:"10"`
	Total     money.Cents `json:"total" minimum:"0" maximum:"100000" doc:"cents; 0 when unknown"`
	MealPrice money.Cents `json:"mealPrice,omitempty" minimum:"0" maximum:"100000" doc:"cents; the part of the total that is the meal, 0 for the whole receipt"`
	Merchant  string      `json:"merchant" maxLength:"200"`
	Note      string      `json:"note" maxLength:"500"`
}

// ReceiptPatch holds optional fields for a partial update to a pending receipt.
// Nil fields keep their stored value.
type ReceiptPatch struct {
	Date      *string      `json:"date,omitempty"`
	Total     *money.Cents `json:"total,omitempty"`
	MealPrice *money.Cents `json:"mealPrice,omitempty"`
	Merchant  *string      `json:"merchant,omitempty"`
	Note      *string      `json:"note,omitempty"`
}

func (in ReceiptInput) validate() (ReceiptInput, error) {
	return in.validateFields(true, true)
}

func (in ReceiptInput) validateFields(checkMerchantLen, checkNoteLen bool) (ReceiptInput, error) {
	if in.Date != "" {
		if err := validDate(in.Date); err != nil {
			return ReceiptInput{}, err
		}
	}
	if in.Total < 0 || in.Total > MaxReceiptTotal {
		return ReceiptInput{}, Invalid("receipt.total", "total must be between 0 and 100000 cents", "max", fmt.Sprint(int64(MaxReceiptTotal)))
	}
	if in.MealPrice < 0 {
		return ReceiptInput{}, Invalid("receipt.meal_price_negative", "the meal price must not be negative")
	}
	if in.MealPrice > in.Total {
		return ReceiptInput{}, Invalid("receipt.meal_price", "the meal price must not exceed the receipt total")
	}
	in.Merchant = strings.TrimSpace(in.Merchant)
	in.Note = strings.TrimSpace(in.Note)
	if checkMerchantLen && utf8.RuneCountInString(in.Merchant) > MaxReceiptMerchant {
		return ReceiptInput{}, Invalid("receipt.merchant_too_long", "the merchant is too long", "max", fmt.Sprint(MaxReceiptMerchant))
	}
	if checkNoteLen && utf8.RuneCountInString(in.Note) > MaxReceiptNote {
		return ReceiptInput{}, Invalid("upload.note_too_long", "the note is too long", "max", fmt.Sprint(MaxReceiptNote))
	}
	return in, nil
}

func validDate(s string) error {
	if _, err := time.Parse(time.DateOnly, s); err != nil {
		return Invalid("receipt.date_invalid", "the date must be YYYY-MM-DD")
	}
	return nil
}

// PatchPendingReceipt merges only supplied fields onto a pending receipt inside
// one transaction. Checked receipts are rejected.
func (a *App) PatchPendingReceipt(ctx context.Context, u *User, id int64, patch ReceiptPatch, via string) (*Receipt, error) {
	err := a.tx(ctx, func(tx *sql.Tx) error {
		var status string
		var cur ReceiptInput
		var d sql.NullString
		var tot, meal sql.NullInt64
		err := tx.QueryRowContext(ctx, `SELECT status, date, total, meal_price, merchant, note FROM receipts WHERE id = ? AND employee_id = ?`, id, u.EmployeeID).
			Scan(&status, &d, &tot, &meal, &cur.Merchant, &cur.Note)
		if err != nil {
			return notFound(err)
		}
		if status != "pending" {
			return Invalid("receipt.checked", "only pending receipts can be updated")
		}
		if patch == (ReceiptPatch{}) {
			return nil
		}
		cur.Date = d.String
		if tot.Valid {
			cur.Total = money.Cents(tot.Int64)
		}
		if meal.Valid {
			cur.MealPrice = money.Cents(meal.Int64)
		}
		merged := mergeReceiptPatch(cur, patch)
		merged, err = merged.validateFields(patch.Merchant != nil, patch.Note != nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE receipts SET date = ?, total = ?, meal_price = ?, merchant = ?, note = ? WHERE id = ? AND employee_id = ? AND status = 'pending'`,
			nullable(merged.Date), nullable(merged.Total), nullable(merged.MealPrice), merged.Merchant, merged.Note, id, u.EmployeeID); err != nil {
			return err
		}
		auditData := map[string]any{"patch": normalizedPatch(patch)}
		if via != "" {
			auditData["via"] = via
		}
		return a.audit(ctx, tx, u.ID, "receipt", id, "update", "", auditData)
	})
	if err != nil {
		return nil, err
	}
	return a.GetReceipt(ctx, u, id)
}

func mergeReceiptPatch(cur ReceiptInput, p ReceiptPatch) ReceiptInput {
	if p.Date != nil {
		cur.Date = *p.Date
	}
	if p.Total != nil {
		cur.Total = *p.Total
	}
	if p.MealPrice != nil {
		cur.MealPrice = *p.MealPrice
	}
	if p.Merchant != nil {
		cur.Merchant = *p.Merchant
	}
	if p.Note != nil {
		cur.Note = *p.Note
	}
	return cur
}

func normalizedPatch(p ReceiptPatch) ReceiptPatch {
	if p.Merchant != nil {
		s := strings.TrimSpace(*p.Merchant)
		p.Merchant = &s
	}
	if p.Note != nil {
		s := strings.TrimSpace(*p.Note)
		p.Note = &s
	}
	return p
}
