package app

import (
	"context"
	"errors"
	"testing"

	"github.com/blackdark/mahlzeit/internal/calc"
)

func TestMealChoiceFlow(t *testing.T) {
	ctx := context.Background()
	a, u := newTestApp(t, nil)
	settings := Settings{CompanyName: "Muster GmbH", State: "BW", EmployeeName: "Max Muster", TaxModel: "A"}
	must(a.SaveSettings(ctx, u, settings))
	r := must(a.Import(ctx, u, "upload", "bon.png", receiptImage(1), ImportOptions{}))
	must(a.CheckReceipt(ctx, u, r.ID, ReceiptInput{Date: "2026-09-01", Total: 900, Merchant: "REWE"}))

	var refused *Error
	if _, err := a.SetMeal(ctx, u, "2026-09-01", calc.Breakfast); !errors.As(err, &refused) || refused.Code != "day.meal_choice_off" {
		t.Fatalf("meal with the choice off: %v", err)
	}

	settings.MealChoice = true
	if got := must(a.SaveSettings(ctx, u, settings)); !got.MealChoice {
		t.Fatal("meal choice not saved")
	}
	if m := must(a.SetMeal(ctx, u, "2026-09-01", calc.Breakfast)); m.Result.Totals.Allowance != 547 {
		t.Fatalf("breakfast: %+v", m.Result.Totals)
	}

	settings.MealChoice = false
	must(a.SaveSettings(ctx, u, settings))
	if m := must(a.GetMonth(ctx, u, "2026-09")); m.Result.Totals.Allowance != 767 || m.Result.Days[0].Meal != calc.Lunch {
		t.Fatalf("choice off again: %+v", m.Result)
	}

	settings.MealChoice = true
	must(a.SaveSettings(ctx, u, settings))
	must(a.CloseMonth(ctx, u, "2026-09"))
	settings.MealChoice = false
	must(a.SaveSettings(ctx, u, settings))
	if m := must(a.GetMonth(ctx, u, "2026-09")); m.Reports[0].Payout != 547 || m.Result.Days[0].Meal != calc.Breakfast {
		t.Fatalf("closed month: %+v", m)
	}
	if _, err := a.SetMeal(ctx, u, "2026-09-01", calc.Dinner); !errors.Is(err, ErrMonthClosed) {
		t.Fatalf("meal in closed month: %v", err)
	}
}
