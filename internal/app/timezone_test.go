package app

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestTodayFollowsTheConfiguredTimeZone(t *testing.T) {
	a, u := newTestApp(t, nil)
	ctx := context.Background()
	a.Cfg.TimeZone = must(time.LoadLocation("Europe/Berlin"))
	a.now = func() time.Time { return time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC) } // 00:30 on 1 January in Berlin

	r := must(a.ImportData(ctx, u, "r.json", []byte(`{"date":"2027-01-01","total":1000,"merchant":"Kantine"}`)))[0]
	if slices.Contains(r.Warnings, "future_date") {
		t.Errorf("a receipt of today is reported as a future one: %v", r.Warnings)
	}
	if r = must(a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: r.Date, Total: r.Total, Merchant: r.Merchant})); r.Number != "B-2027-0001" {
		t.Errorf("number = %q, want B-2027-0001", r.Number)
	}
	if m := must(a.GetMonth(ctx, u, "2027-01")); slices.Contains(m.Blockers, "future_month") {
		t.Errorf("the current month is reported as a future one: %v", m.Blockers)
	}
	if m := must(a.GetMonth(ctx, u, "2027-02")); !slices.Contains(m.Blockers, "future_month") {
		t.Errorf("the next month is not reported as a future one: %v", m.Blockers)
	}
}

func TestReportTimeFollowsTheConfiguredTimeZone(t *testing.T) {
	a, u := newTestApp(t, nil)
	ctx := context.Background()
	a.Cfg.TimeZone = must(time.LoadLocation("America/New_York"))
	a.now = func() time.Time { return time.Date(2026, 11, 5, 23, 30, 0, 0, time.UTC) }

	r := must(a.ImportData(ctx, u, "r.json", []byte(`{"date":"2026-10-05","total":1000,"merchant":"Kantine"}`)))[0]
	must(a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: r.Date, Total: r.Total, Merchant: r.Merchant}))
	must(a.CloseMonth(ctx, u, "2026-10"))

	var generated string
	if err := a.DB.QueryRow(`SELECT snapshot_json ->> 'generatedAt' FROM reports`).Scan(&generated); err != nil {
		t.Fatal(err)
	}
	if generated != "05.11.2026 18:30" {
		t.Errorf("report time = %q, want 05.11.2026 18:30", generated)
	}
}
