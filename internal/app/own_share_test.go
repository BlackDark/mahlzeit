package app

import (
	"bytes"
	"context"
	"testing"
)

func TestDeductOwnShareIsOnForNewAccounts(t *testing.T) {
	a, u := newTestApp(t, nil)
	if s := must(a.GetSettings(context.Background(), u)); !s.DeductOwnShare {
		t.Fatal("own payment not deducted by default")
	}
}

// A month closed before the option was on keeps its amounts until the
// employee reopens and closes it again.
func TestDeductOwnShareAppliesToClosedMonthOnlyAfterReopening(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	settings := Settings{CompanyName: "Muster GmbH", State: "BW", EmployeeName: "Max Muster", TaxModel: "A"}
	must(a.SaveSettings(ctx, u, settings))
	r := must(a.Import(ctx, u, "upload", "bon.png", receiptImage(1), ImportOptions{}))
	must(a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: "2026-09-01", Total: 900, Merchant: "REWE"}))
	v1 := must(a.CloseMonth(ctx, u, "2026-09")).Reports[0]
	v1PDF, _ := must2(a.ReportFile(ctx, u, v1.ID))
	must(a.SetPaid(ctx, u, "2026-09", "2026-10-01"))

	settings.DeductOwnShare = true
	if got := must(a.SaveSettings(ctx, u, settings)); !got.DeductOwnShare {
		t.Fatal("option not saved")
	}
	if m := must(a.GetMonth(ctx, u, "2026-09")); m.Result.Totals.Taxable != 457 || m.Result.OwnShareDeducted {
		t.Fatalf("closed month changed: %+v", m.Result)
	}
	if _, err := a.ReopenMonth(ctx, u, "2026-09", "Eigenanteil"); err == nil {
		t.Fatal("paid month reopened")
	}

	must(a.SetPaid(ctx, u, "2026-09", ""))
	must(a.ReopenMonth(ctx, u, "2026-09", "Eigenanteil abgezogen"))
	m := must(a.CloseMonth(ctx, u, "2026-09"))
	if tot := m.Result.Totals; tot.Taxable != 324 || tot.Allowance != 767 || !m.Result.OwnShareDeducted {
		t.Fatalf("corrected month: %+v", m.Result)
	}
	if len(m.Reports) != 2 || m.Reports[0].Version != 2 {
		t.Fatalf("reports: %+v", m.Reports)
	}
	if again, _ := must2(a.ReportFile(ctx, u, v1.ID)); !bytes.Equal(again, v1PDF) {
		t.Fatal("version 1 changed")
	}
}
