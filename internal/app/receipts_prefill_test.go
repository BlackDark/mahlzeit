package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/blackdark/mahlzeit/internal/money"
)

func TestImportPrefillAndSkipExtraction(t *testing.T) {
	ctx := context.Background()
	reader := &controlledReader{calls: make(chan readingCall, 6)}
	a, u := newTestApp(t, reader)
	runReader(t, a)

	prefilled := must(a.Import(ctx, u, "upload", "lunch.png", receiptImage(171), ImportOptions{
		ReceiptInput: ReceiptInput{
			Date:      "2026-11-05",
			Total:     1250,
			MealPrice: 890,
			Merchant:  "  REWE  ",
			Note:      "  Salat  ",
		},
		Via: "mcp",
	}))
	if prefilled.Status != "pending" || prefilled.Extraction != "off" {
		t.Fatalf("prefilled status/extraction = %s/%s", prefilled.Status, prefilled.Extraction)
	}
	if prefilled.Date != "2026-11-05" || prefilled.Total != 1250 || prefilled.MealPrice != 890 || prefilled.Merchant != "REWE" || prefilled.Note != "Salat" {
		t.Fatalf("prefilled fields = %+v", prefilled)
	}
	if _, err := a.RetryExtraction(ctx, u, prefilled.ID); err == nil {
		t.Fatal("RetryExtraction accepted extraction=off receipt")
	}

	var auditJSON string
	if err := a.DB.QueryRow(`SELECT data_json FROM audit_log WHERE entity = 'receipt' AND entity_id = ? AND action = 'import'`, prefilled.ID).Scan(&auditJSON); err != nil {
		t.Fatal(err)
	}
	var auditData struct {
		Via       string       `json:"via"`
		Prefilled ReceiptInput `json:"prefilled"`
	}
	if err := json.Unmarshal([]byte(auditJSON), &auditData); err != nil || auditData.Via != "mcp" || auditData.Prefilled.Total != 1250 || auditData.Prefilled.MealPrice != 890 {
		t.Fatalf("import audit = %s", auditJSON)
	}

	webWithNote := must(a.Import(ctx, u, "upload", "web.png", receiptImage(176), ImportOptions{
		ReceiptInput:   ReceiptInput{Note: "plain note"},
		SkipExtraction: true,
	}))
	if err := a.DB.QueryRow(`SELECT data_json FROM audit_log WHERE entity = 'receipt' AND entity_id = ? AND action = 'import'`, webWithNote.ID).Scan(&auditJSON); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(auditJSON, `"prefilled"`) {
		t.Fatalf("web note import recorded prefilled: %s", auditJSON)
	}

	skipped := must(a.Import(ctx, u, "upload", "skip.png", receiptImage(172), ImportOptions{SkipExtraction: true, Via: "mcp"}))
	if skipped.Status != "pending" || skipped.Extraction != "off" {
		t.Fatalf("skipped status/extraction = %s/%s", skipped.Status, skipped.Extraction)
	}

	dateOnly := must(a.Import(ctx, u, "upload", "date.png", receiptImage(173), ImportOptions{
		ReceiptInput: ReceiptInput{Date: "2026-11-06"},
		Via:          "mcp",
	}))
	if dateOnly.Extraction != "queued" && dateOnly.Extraction != "processing" {
		t.Fatalf("date-only extraction = %s", dateOnly.Extraction)
	}
	nextReading(t, reader).result <- readingResult{ex: Extraction{Date: "2026-11-01", Total: 650, Merchant: "AI Name"}}
	dateOnly = waitExtraction(t, a, u, dateOnly.ID, "done")
	if dateOnly.Date != "2026-11-06" || dateOnly.Total != 650 || dateOnly.Merchant != "AI Name" {
		t.Fatalf("date-only after extraction = %+v", dateOnly)
	}

	totalOnly := must(a.Import(ctx, u, "upload", "total.png", receiptImage(177), ImportOptions{
		ReceiptInput: ReceiptInput{Total: 780},
		Via:          "mcp",
	}))
	if totalOnly.Extraction != "queued" && totalOnly.Extraction != "processing" {
		t.Fatalf("total-only extraction = %s", totalOnly.Extraction)
	}
	nextReading(t, reader).result <- readingResult{ex: Extraction{Date: "2026-11-07", Total: 999, MealPrice: 600, Merchant: "Bäcker"}}
	totalOnly = waitExtraction(t, a, u, totalOnly.ID, "done")
	if totalOnly.Date != "2026-11-07" || totalOnly.Total != 780 || totalOnly.MealPrice != 600 || totalOnly.Merchant != "Bäcker" {
		t.Fatalf("total-only after extraction = %+v", totalOnly)
	}

	totalTooLowForMeal := must(a.Import(ctx, u, "upload", "total-low.png", receiptImage(180), ImportOptions{
		ReceiptInput: ReceiptInput{Total: 780},
		Via:          "mcp",
	}))
	nextReading(t, reader).result <- readingResult{ex: Extraction{Date: "2026-11-07", Total: 999, MealPrice: 850, Merchant: "Bäcker"}}
	totalTooLowForMeal = waitExtraction(t, a, u, totalTooLowForMeal.ID, "done")
	if totalTooLowForMeal.Total != 780 || totalTooLowForMeal.MealPrice != 0 {
		t.Fatalf("total-only rejected mealPrice above total = %+v", totalTooLowForMeal)
	}

	totalAndMeal := must(a.Import(ctx, u, "upload", "total-meal.png", receiptImage(181), ImportOptions{
		ReceiptInput: ReceiptInput{Total: 780, MealPrice: 500},
		Via:          "mcp",
	}))
	nextReading(t, reader).result <- readingResult{ex: Extraction{Date: "2026-11-07", Total: 999, MealPrice: 600, Merchant: "Bäcker"}}
	totalAndMeal = waitExtraction(t, a, u, totalAndMeal.ID, "done")
	if totalAndMeal.Total != 780 || totalAndMeal.MealPrice != 500 {
		t.Fatalf("prefilled mealPrice overwritten = %+v", totalAndMeal)
	}

	merchantOnly := must(a.Import(ctx, u, "upload", "merchant.png", receiptImage(178), ImportOptions{
		ReceiptInput: ReceiptInput{Merchant: "Kantine"},
		Via:          "mcp",
	}))
	nextReading(t, reader).result <- readingResult{ex: Extraction{Date: "2026-11-08", Total: 540, Merchant: "AI Name"}}
	merchantOnly = waitExtraction(t, a, u, merchantOnly.ID, "done")
	if merchantOnly.Merchant != "Kantine" || merchantOnly.Date != "2026-11-08" || merchantOnly.Total != 540 {
		t.Fatalf("merchant-only after extraction = %+v", merchantOnly)
	}

	select {
	case <-reader.calls:
		t.Fatal("reader was called for skipped receipt")
	default:
	}
}

func TestImportValidation(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	img := receiptImage(174)

	cases := []struct {
		name string
		in   ReceiptInput
		code string
		max  string
	}{
		{"bad date", ReceiptInput{Date: "11/2026"}, "receipt.date_invalid", ""},
		{"negative total", ReceiptInput{Total: -1}, "receipt.total", "100000"},
		{"total above max", ReceiptInput{Total: MaxReceiptTotal + 1}, "receipt.total", "100000"},
		{"negative meal price", ReceiptInput{Total: 500, MealPrice: -1}, "receipt.meal_price_negative", ""},
		{"meal price without total", ReceiptInput{MealPrice: 500}, "receipt.meal_price", ""},
		{"meal price above total", ReceiptInput{Total: 500, MealPrice: 501}, "receipt.meal_price", ""},
		{"merchant too long", ReceiptInput{Merchant: strings.Repeat("ä", MaxReceiptMerchant+1)}, "receipt.merchant_too_long", "200"},
		{"note too long", ReceiptInput{Note: strings.Repeat("ü", MaxReceiptNote+1)}, "upload.note_too_long", "500"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := a.Import(ctx, u, "upload", "x.png", img, ImportOptions{ReceiptInput: tc.in})
			var ae *Error
			if !errors.As(err, &ae) || ae.Code != tc.code {
				t.Fatalf("Import err = %v, want code %s", err, tc.code)
			}
			if tc.max != "" && ae.Params["max"] != tc.max {
				t.Fatalf("Import err params = %+v, want max=%s", ae.Params, tc.max)
			}
		})
	}

	ok := must(a.Import(ctx, u, "upload", "ok.png", img, ImportOptions{
		ReceiptInput: ReceiptInput{
			Date:      "2026-11-05",
			Total:     MaxReceiptTotal,
			MealPrice: MaxReceiptTotal,
			Merchant:  " " + strings.Repeat("ä", MaxReceiptMerchant) + " ",
			Note:      " " + strings.Repeat("ü", MaxReceiptNote) + " ",
		},
	}))
	if ok.Total != MaxReceiptTotal || utf8.RuneCountInString(ok.Merchant) != MaxReceiptMerchant || utf8.RuneCountInString(ok.Note) != MaxReceiptNote {
		t.Fatalf("boundary import = %+v", ok)
	}
}

func TestPatchPendingReceipt(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	r := must(a.Import(ctx, u, "upload", "bon.png", receiptImage(175), ImportOptions{
		ReceiptInput: ReceiptInput{
			Date:      "2026-11-05",
			Total:     1200,
			MealPrice: 800,
			Merchant:  "REWE",
			Note:      "Mittag",
		},
	}))

	var auditsBefore int
	if err := a.DB.QueryRow(`SELECT count(*) FROM audit_log WHERE entity = 'receipt' AND entity_id = ?`, r.ID).Scan(&auditsBefore); err != nil {
		t.Fatal(err)
	}
	noop := must(a.PatchPendingReceipt(ctx, u, r.ID, ReceiptPatch{}, "mcp"))
	var auditsAfter int
	if err := a.DB.QueryRow(`SELECT count(*) FROM audit_log WHERE entity = 'receipt' AND entity_id = ?`, r.ID).Scan(&auditsAfter); err != nil {
		t.Fatal(err)
	}
	if noop.Merchant != "REWE" || auditsAfter != auditsBefore {
		t.Fatalf("empty patch mutated state or audit: audits %d -> %d", auditsBefore, auditsAfter)
	}

	merchant := "  Edeka  "
	patched := must(a.PatchPendingReceipt(ctx, u, r.ID, ReceiptPatch{Merchant: &merchant}, "mcp"))
	if patched.Date != "2026-11-05" || patched.Total != 1200 || patched.MealPrice != 800 || patched.Merchant != "Edeka" || patched.Note != "Mittag" {
		t.Fatalf("partial patch overwrote untouched fields: %+v", patched)
	}

	var auditJSON string
	if err := a.DB.QueryRow(`SELECT data_json FROM audit_log WHERE entity = 'receipt' AND entity_id = ? AND action = 'update' ORDER BY id DESC LIMIT 1`, r.ID).Scan(&auditJSON); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(auditJSON, `"via":"mcp"`) || !strings.Contains(auditJSON, `"merchant":"Edeka"`) {
		t.Fatalf("patch audit = %s", auditJSON)
	}

	tooLow := money.Cents(700)
	if _, err := a.PatchPendingReceipt(ctx, u, r.ID, ReceiptPatch{Total: &tooLow}, "mcp"); !hasCode(err, "receipt.meal_price") {
		t.Fatalf("total below existing mealPrice err = %v", err)
	}
	tooHighMeal := money.Cents(1300)
	if _, err := a.PatchPendingReceipt(ctx, u, r.ID, ReceiptPatch{MealPrice: &tooHighMeal}, "mcp"); !hasCode(err, "receipt.meal_price") {
		t.Fatalf("mealPrice above existing total err = %v", err)
	}
	if _, err := a.PatchPendingReceipt(ctx, u, r.ID+999, ReceiptPatch{Merchant: &merchant}, "mcp"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown ID err = %v", err)
	}

	// Legacy pending receipts with long mail subjects stay patchable on other fields.
	if _, err := a.DB.Exec(`UPDATE receipts SET note = ? WHERE id = ?`, strings.Repeat("s", MaxReceiptNote+100), r.ID); err != nil {
		t.Fatal(err)
	}
	renamed := "Tegut"
	patched = must(a.PatchPendingReceipt(ctx, u, r.ID, ReceiptPatch{Merchant: &renamed}, "mcp"))
	if patched.Merchant != "Tegut" {
		t.Fatalf("legacy long-note patch = %+v", patched)
	}

	zero := money.Cents(0)
	emptyDate := ""
	emptyNote := ""
	cleared := must(a.PatchPendingReceipt(ctx, u, r.ID, ReceiptPatch{Date: &emptyDate, Total: &zero, MealPrice: &zero, Note: &emptyNote}, "mcp"))
	if cleared.Date != "" || cleared.Total != 0 || cleared.MealPrice != 0 || cleared.Merchant != "Tegut" || cleared.Note != "" {
		t.Fatalf("cleared = %+v", cleared)
	}

	must(a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: "2026-11-05", Total: 900, Merchant: "Tegut"}))
	other := "Aldi"
	if _, err := a.PatchPendingReceipt(ctx, u, r.ID, ReceiptPatch{Merchant: &other}, "mcp"); !hasCode(err, "receipt.checked") {
		t.Fatalf("checked patch err = %v", err)
	}
	if after := must(a.GetReceipt(ctx, u, r.ID)); after.Merchant != "Tegut" {
		t.Fatalf("checked receipt modified: %+v", after)
	}

	if _, err := a.UpdateReceipt(ctx, u, r.ID, ReceiptInput{Date: "2026-11-05", Total: MaxReceiptTotal + 1}); !hasCode(err, "receipt.total") {
		t.Fatalf("UpdateReceipt total above max err = %v", err)
	}
}

func TestPatchDuringReadingKeepsPatchedValues(t *testing.T) {
	ctx := context.Background()
	reader := &controlledReader{calls: make(chan readingCall, 2)}
	a, u := newTestApp(t, reader)
	r := must(a.Import(ctx, u, "upload", "receipt.png", receiptImage(179), ImportOptions{}))
	runReader(t, a)
	call := nextReading(t, reader)
	merchant := "Patched"
	total := money.Cents(750)
	must(a.PatchPendingReceipt(ctx, u, r.ID, ReceiptPatch{Total: &total, Merchant: &merchant}, "mcp"))
	call.result <- readingResult{ex: Extraction{Date: "2026-11-09", Total: 990, Merchant: "AI"}}
	r = waitExtraction(t, a, u, r.ID, "done")
	if r.Status != "pending" || r.Date != "2026-11-09" || r.Total != 750 || r.Merchant != "Patched" {
		t.Fatalf("reading overwrote patched values: %+v", r)
	}
}

func hasCode(err error, code string) bool {
	var ae *Error
	return errors.As(err, &ae) && ae.Code == code
}
