package mcpserver

import (
	"context"
	"encoding/base64"
	"fmt"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/blackdark/mahlzeit/internal/app"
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
		Filename string `json:"filename" jsonschema:"original file name, e.g. lunch.jpg"`
		Content  string `json:"content" jsonschema:"file bytes in standard base64 (JPEG, PNG or PDF, at most 25 MiB)"`
		Note     string `json:"note,omitempty" jsonschema:"optional note for the user; at most 500 characters"`
	}
)

// maxNote matches the note limit of the web upload.
const maxNote = 500

var (
	readOnly = &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: new(false)}
	// Open world: with a cloud reader set up, an upload is sent to that provider.
	additive = &mcp.ToolAnnotations{DestructiveHint: new(false)}
)

// register adds the tools. They are few and task-shaped: reading months
// and receipts and filing receipts. Checking receipts and closing, reopening
// or paying months stay with the user in the web app, because they change
// what is paid out and taxed.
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
	add(s, t, "get_receipt_image", "The first page of an uploaded receipt as a PNG image, to look at it.", readOnly,
		func(ctx context.Context, u *app.User, in idInput) (*mcp.CallToolResult, error) {
			data, mime, _, err := a.ReceiptFile(ctx, u, in.ID, true)
			if err != nil {
				return nil, err
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{Data: data, MIMEType: mime}}}, nil
		})
	add(s, t, "upload_receipt", "Upload a receipt file. It starts as pending and is read automatically when receipt reading is set up; the user checks it in the web app. An identical file gets the warning duplicate.", additive,
		func(ctx context.Context, u *app.User, in uploadInput) (*app.Receipt, error) {
			data, err := base64.StdEncoding.DecodeString(in.Content)
			if err != nil {
				return nil, app.Invalid("upload.base64", "content is not valid base64")
			}
			// The same bound as the web upload, checked before the receipt is stored.
			if utf8.RuneCountInString(in.Note) > maxNote {
				return nil, app.Invalid("upload.note_too_long", "the note is too long", "max", fmt.Sprint(maxNote))
			}
			return a.Import(ctx, u, "upload", in.Filename, data, in.Note, nil)
		})
}

func add[In, Out any](s *mcp.Server, t *tools, name, description string, hints *mcp.ToolAnnotations, call func(context.Context, *app.User, In) (Out, error)) {
	mcp.AddTool(s, &mcp.Tool{Name: name, Description: description, Annotations: hints}, handle(t, call))
}
