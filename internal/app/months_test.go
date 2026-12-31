package app

import (
	"context"
	"testing"

	"github.com/blackdark/mahlzeit/internal/calc"
	"github.com/blackdark/mahlzeit/internal/money"
)

func TestListMonthsSummary(t *testing.T) {
	a, u := newTestApp(t, nil)
	ctx := context.Background()

	// Checked receipt in 2026-09 (1 counted day) + pending receipt in 2026-09.
	r1 := must(a.Import(ctx, u, "upload", "a.png", receiptImage(10), ImportOptions{}))
	must(a.CheckReceipt(ctx, u, r1.ID, ReceiptInput{Date: "2026-09-02", Total: 850, Merchant: "REWE"}))
	r2 := must(a.Import(ctx, u, "upload", "b.png", receiptImage(20), ImportOptions{}))
	must(a.UpdateReceipt(ctx, u, r2.ID, ReceiptInput{Date: "2026-09-03", Total: 600, Merchant: "Lidl"}))

	// Checked receipt in 2026-08 with proveDays enabled.
	r3 := must(a.Import(ctx, u, "upload", "c.png", receiptImage(30), ImportOptions{}))
	must(a.CheckReceipt(ctx, u, r3.ID, ReceiptInput{Date: "2026-08-03", Total: 500, Merchant: "Bäcker"}))
	must(a.SetProveDays(ctx, u, "2026-08", true))

	list := must(a.ListMonths(ctx, u))
	if len(list) != 2 {
		t.Fatalf("got %d months, want 2", len(list))
	}

	sep, aug := list[0], list[1]
	if sep.Month != "2026-09" || sep.Days != 1 || sep.DayLimit != calc.DefaultDayLimit || sep.ProveDays || sep.Pending != 1 || sep.Payout != money.Cents(767) {
		t.Fatalf("unexpected 2026-09 summary: %+v", sep)
	}
	if aug.Month != "2026-08" || aug.Days != 1 || !aug.ProveDays || aug.WorkingDays == 0 || aug.Pending != 0 || aug.Payout != money.Cents(500) {
		t.Fatalf("unexpected 2026-08 summary: %+v", aug)
	}
}
