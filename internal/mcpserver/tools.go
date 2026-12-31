package mcpserver

import (
	"context"
	"encoding/base64"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/blackdark/mahlzeit/internal/app"
	"github.com/blackdark/mahlzeit/internal/money"
)

type (
	noInput    struct{}
	monthInput struct {
		Month string `json:"month" jsonschema:"month as YYYY-MM"`
	}
	idInput struct {
		ID int64 `json:"id" jsonschema:"receipt ID from list_receipts"`
	}
	receiptsInput struct {
		Month   string `json:"month,omitempty" jsonschema:"YYYY-MM; only receipts dated in that month"`
		Undated bool   `json:"undated,omitempty" jsonschema:"only receipts without a date; month is ignored"`
		Status  string `json:"status,omitempty" jsonschema:"pending (still to check) or checked; omit for both"`
	}
	uploadInput struct {
		Filename       string      `json:"filename" jsonschema:"original file name, e.g. lunch.jpg"`
		Content        string      `json:"content" jsonschema:"file bytes in standard base64 (JPEG, PNG or PDF, at most 25 MiB)"`
		Date           string      `json:"date,omitempty" jsonschema:"optional receipt date as YYYY-MM-DD"`
		Total          money.Cents `json:"total,omitempty" jsonschema:"optional receipt total in integer EUR cents (1 to 100000); passing both date and total skips automatic AI reading"`
		MealPrice      money.Cents `json:"mealPrice,omitempty" jsonschema:"optional meal price in integer EUR cents (at most total); pass this when the receipt includes non-meal items"`
		Merchant       string      `json:"merchant,omitempty" jsonschema:"optional merchant name; at most 200 characters"`
		Note           string      `json:"note,omitempty" jsonschema:"optional note for the user; at most 500 characters"`
		SkipExtraction bool        `json:"skipExtraction,omitempty" jsonschema:"set true to skip automatic AI receipt reading (one-way: extraction stays off)"`
	}
	updateInput struct {
		ID        int64        `json:"id" jsonschema:"pending receipt ID from list_receipts"`
		Date      *string      `json:"date,omitempty" jsonschema:"receipt date as YYYY-MM-DD, or empty string to clear"`
		Total     *money.Cents `json:"total,omitempty" jsonschema:"receipt total in integer EUR cents (0 clears, 1 to 100000)"`
		MealPrice *money.Cents `json:"mealPrice,omitempty" jsonschema:"meal price in integer EUR cents (0 means whole receipt counts; at most total)"`
		Merchant  *string      `json:"merchant,omitempty" jsonschema:"merchant name (at most 200 characters; empty string clears, omitted leaves unchanged)"`
		Note      *string      `json:"note,omitempty" jsonschema:"note for the user (at most 500 characters; empty string clears, omitted leaves unchanged)"`
	}
)

var (
	readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(false)}
	// Open world: with a cloud reader set up, an upload may be sent to that provider.
	additive = &mcp.ToolAnnotations{DestructiveHint: new(false)}
	mutating = &mcp.ToolAnnotations{DestructiveHint: new(true), IdempotentHint: true, OpenWorldHint: new(false)}
)

// register adds the tools. They are few and task-shaped: reading months
// and receipts, filing receipts and updating pending receipts. Checking
// receipts and closing, reopening or paying months stay with the user in
// the web app, because they change what is paid out and taxed.
func (t *tools) register(s *mcp.Server) {
	a := t.app
	add(s, t, "list_months", "All months with status (open, closed, paid), payout and archived report versions.", readOnly,
		func(ctx context.Context, u *app.User, _ noInput) ([]app.MonthSummary, error) {
			return a.ListMonths(ctx, u)
		})
	add(s, t, "get_month", "One month computed now (open) or as archived (closed, paid): day lines with allowance, taxable part and rule IDs, totals, receipts still to check and blockers for closing.", readOnly,
		func(ctx context.Context, u *app.User, in monthInput) (*app.Month, error) {
			return a.GetMonth(ctx, u, in.Month)
		})
	add(s, t, "list_receipts", "Receipts with date, total, meal, status, values read from them and warnings.", readOnly,
		func(ctx context.Context, u *app.User, in receiptsInput) ([]*app.Receipt, error) {
			if in.Status != "" && in.Status != "pending" && in.Status != "checked" {
				return nil, app.Invalid("validation", "status must be pending or checked")
			}
			return a.ListReceipts(ctx, u, app.ReceiptFilter{Month: in.Month, Undated: in.Undated, Status: in.Status})
		})
	add(s, t, "get_receipt", "One receipt with the values read from it and its warnings.", readOnly,
		func(ctx context.Context, u *app.User, in idInput) (*app.Receipt, error) {
			return a.GetReceipt(ctx, u, in.ID)
		})
	add(s, t, "get_receipt_image", "The first page of an uploaded receipt as a PNG image, to look at it. Only page 1 is returned; check pages for multi-page PDFs.", readOnly,
		func(ctx context.Context, u *app.User, in idInput) (*mcp.CallToolResult, error) {
			data, mime, _, err := a.ReceiptFile(ctx, u, in.ID, true)
			if err != nil {
				return nil, err
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{Data: data, MIMEType: mime}}}, nil
		})
	add(s, t, "upload_receipt", "Upload a receipt file (JPEG, PNG or PDF). It starts as pending; the user checks it in the web app. Optionally prefill date, total, mealPrice, merchant and note (amounts in integer EUR cents; pass mealPrice when the receipt includes non-meal items). Automatic AI reading is skipped when skipExtraction is true or when both date and total are supplied (one-way: extraction stays off). An identical file gets the warning duplicate.", additive,
		func(ctx context.Context, u *app.User, in uploadInput) (*app.Receipt, error) {
			data, err := base64.StdEncoding.DecodeString(in.Content)
			if err != nil {
				return nil, app.Invalid("upload.base64", "content is not valid base64")
			}
			return a.Import(ctx, u, "upload", in.Filename, data, app.ImportOptions{
				ReceiptInput: app.ReceiptInput{
					Date:      in.Date,
					Total:     in.Total,
					MealPrice: in.MealPrice,
					Merchant:  in.Merchant,
					Note:      in.Note,
				},
				SkipExtraction: in.SkipExtraction,
				Via:            "mcp",
			})
		})
	add(s, t, "update_receipt", "Update fields on a pending receipt; omitted fields stay unchanged. Checked receipts cannot be edited here. Amounts are integer EUR cents; pass mealPrice when the receipt includes non-meal items. Note: get_receipt_image returns only page 1, so check pages on multi-page PDFs before filling values.", mutating,
		func(ctx context.Context, u *app.User, in updateInput) (*app.Receipt, error) {
			return a.PatchPendingReceipt(ctx, u, in.ID, app.ReceiptPatch{
				Date:      in.Date,
				Total:     in.Total,
				MealPrice: in.MealPrice,
				Merchant:  in.Merchant,
				Note:      in.Note,
			}, "mcp")
		})
}

func add[In, Out any](s *mcp.Server, t *tools, name, description string, hints *mcp.ToolAnnotations, call func(context.Context, *app.User, In) (Out, error)) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: description, Annotations: hints}, handle(t, call))
}
