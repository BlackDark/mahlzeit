package calc

import (
	"fmt"
	"slices"
	"testing"

	"github.com/blackdark/mahlzeit/internal/money"
)

func TestDeductOwnShare(t *testing.T) {
	const date = "2026-10-05"
	for _, tt := range []struct {
		model              TaxModel
		meal               Meal
		total              money.Cents
		allowance, taxable money.Cents
	}{
		{ModelFlat, Lunch, 300, 300, 300}, // below the benefit value: capped at the allowance
		{ModelFlat, Lunch, 767, 767, 457}, // no own payment
		{ModelFlat, Lunch, 900, 767, 324}, // own payment 1.33
		{ModelFlat, Lunch, 1223, 767, 1},  // own payment 4.56
		{ModelFlat, Lunch, 1224, 767, 0},  // own payment covers the benefit value
		{ModelFlat, Lunch, 1300, 767, 0},  // H 8.1 (7) LStH, Essenmarken example 3
		{ModelIndividual, Lunch, 900, 767, 324},
		{ModelFlat, Breakfast, 600, 547, 184}, // own payment 0.53
	} {
		t.Run(fmt.Sprintf("%s/%s/%d", tt.model, tt.meal, tt.total), func(t *testing.T) {
			in := Input{Month: "2026-10", Model: tt.model, Values: v2026, DeductOwnShare: true, Meals: map[string]Meal{date: tt.meal}, Receipts: []Receipt{{ID: 1, Date: date, Total: tt.total}}}
			res := Compute(in)
			d := res.Days[0]
			if d.Allowance != tt.allowance || d.Taxable != tt.taxable || d.TaxFree != tt.allowance-tt.taxable {
				t.Errorf("day = %+v", d)
			}
			if !res.OwnShareDeducted || !slices.Contains(d.Rules, "R9") {
				t.Errorf("deducted = %v, rules = %v", res.OwnShareDeducted, d.Rules)
			}
			in.DeductOwnShare = false
			off := Compute(in)
			if off.Days[0].Allowance != tt.allowance || off.Totals.Taxable < res.Totals.Taxable || off.OwnShareDeducted || slices.Contains(off.Days[0].Rules, "R9") {
				t.Errorf("off = %+v", off)
			}
		})
	}
}

func TestDeductOwnShareMonthlyTax(t *testing.T) {
	days := dates("2026-10", 1, 2, 5, 6, 7, 8, 9, 12, 13, 14, 15, 16, 19, 20, 21)
	for _, tt := range []struct {
		total money.Cents
		tax   money.Cents
	}{{767, 1807}, {900, 1281}, {1100, 490}, {1224, 0}} {
		got := Compute(Input{Month: "2026-10", Model: ModelFlat, Values: v2026, DeductOwnShare: true, Receipts: receiptsOn(days, tt.total)}).Totals
		if got.CompanyTax != tt.tax || got.Allowance != 15*767 {
			t.Errorf("receipts of %d: %+v, want tax %d", tt.total, got, tt.tax)
		}
	}
}

func TestDeductOwnShareLeavesModelCUnchanged(t *testing.T) {
	in := Input{Month: "2026-10", Model: ModelTaxFree, Values: v2026, Receipts: []Receipt{{ID: 1, Date: "2026-10-05", Total: 600}}}
	off := Compute(in)
	in.DeductOwnShare = true
	on := Compute(in)
	if on.Totals != off.Totals || on.OwnShareDeducted || !slices.Equal(on.Days[0].Rules, off.Days[0].Rules) {
		t.Errorf("on = %+v\noff = %+v", on, off)
	}
}
