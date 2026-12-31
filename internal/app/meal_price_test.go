package app

import (
	"context"
	"testing"

	"github.com/blackdark/mahlzeit/internal/money"
)

type mealPriceReader struct{ asked chan bool }

func (r mealPriceReader) Extract(_ context.Context, _ string, _ []byte, mealPrice bool) (Extraction, error) {
	r.asked <- mealPrice
	ex := Extraction{Date: "2026-09-01", Total: 1240, Merchant: "REWE"}
	if mealPrice {
		ex.MealPrice, ex.ExcludedItems = 850, []string{"Spülmittel 2,49"}
	}
	return ex, nil
}

func TestReaderSuggestsMealPriceWhenSwitchedOn(t *testing.T) {
	for _, on := range []bool{false, true} {
		ctx := context.Background()
		reader := mealPriceReader{asked: make(chan bool, 4)}
		a, u := newTestApp(t, reader)
		settings := *must(a.GetSettings(ctx, u))
		if settings.ReadMealPrice {
			t.Fatal("meal price reading is on by default")
		}
		settings.ReadMealPrice = on
		must(a.SaveSettings(ctx, u, settings))
		untouched := must(a.Import(ctx, u, "upload", "a.png", receiptImage(1), ImportOptions{}))
		edited := must(a.Import(ctx, u, "upload", "b.png", receiptImage(2), ImportOptions{}))
		must(a.UpdateReceipt(ctx, u, edited.ID, ReceiptInput{Total: 700}))
		runReader(t, a)
		untouched = waitExtraction(t, a, u, untouched.ID, "done")
		edited = waitExtraction(t, a, u, edited.ID, "done")

		want := money.Cents(0)
		if on {
			want = 850
		}
		if asked := <-reader.asked; asked != on || untouched.Total != 1240 || untouched.MealPrice != want {
			t.Errorf("on = %v: asked %v, receipt %+v", on, asked, untouched)
		}
		if edited.Total != 700 || edited.MealPrice != 0 {
			t.Errorf("on = %v: the employee's total lost to the reader: %+v", on, edited)
		}
	}
}

func TestMonthCountsMealPrice(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	settings := *must(a.GetSettings(ctx, u))
	settings.CompanyName, settings.State, settings.TaxModel = "Muster GmbH", "BW", "A"
	must(a.SaveSettings(ctx, u, settings))
	r := must(a.Import(ctx, u, "upload", "a.png", receiptImage(1), ImportOptions{}))
	if _, err := a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: "2026-09-01", Total: 800, MealPrice: 801}); err == nil {
		t.Fatal("meal price above the total accepted")
	}
	must(a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: "2026-09-01", Total: 1240, MealPrice: 600, Merchant: "REWE"}))

	m := must(a.CloseMonth(ctx, u, "2026-09"))
	if tot := m.Result.Totals; tot.Receipts != 600 || tot.Allowance != 600 || tot.Taxable != 457 {
		t.Fatalf("totals = %+v", tot)
	}
	if pdf, _ := must2(a.ReportFile(ctx, u, m.Reports[0].ID)); len(pdf) == 0 {
		t.Fatal("empty report")
	}
	if got := must(a.GetReceipt(ctx, u, r.ID)); got.Total != 1240 || got.MealPrice != 600 {
		t.Fatalf("receipt = %+v", got)
	}
}
