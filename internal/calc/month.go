// Package calc computes a month's meal allowances. It is the only place for
// tax rules; functions are pure and every day line names the rules it used
// (IDs from docs/CALCULATION_RULES.md).
package calc

import (
	"cmp"
	"slices"
	"time"

	"github.com/blackdark/mahlzeit/internal/money"
	"github.com/blackdark/mahlzeit/internal/rates"
)

// TaxModel says how the taxable part of an allowance is taxed.
type TaxModel string

// Tax models (Versteuerungsmodell).
const (
	ModelFlat       TaxModel = "A" // company pays 25 % flat tax
	ModelIndividual TaxModel = "B" // taxed through payroll
	ModelTaxFree    TaxModel = "C" // allowance up to the top-up only
)

// Valid reports whether m is a known model.
func (m TaxModel) Valid() bool {
	return m == ModelFlat || m == ModelIndividual || m == ModelTaxFree
}

// Rates in basis points.
const (
	flatTaxBP = 2500 // § 40 Abs. 2 Satz 1 Nr. 1 EStG
	soliBP    = 550  // § 4 SolZG
)

// DefaultDayLimit is the 15-day simplification (R4).
const DefaultDayLimit = 15

// Receipt is a checked receipt dated in the month.
type Receipt struct {
	ID    int64
	Date  string // YYYY-MM-DD
	Total money.Cents
}

// Input is everything one month's calculation depends on.
type Input struct {
	Month          string // YYYY-MM
	Model          TaxModel
	DayLimit       int
	Values         *rates.Values // nil when the year has no values
	Receipts       []Receipt
	Selected       map[string]int64  // date → explicitly selected receipt; 0 means automatic
	Combined       map[string]bool   // dates whose receipts are combined into one meal
	Meals          map[string]Meal   // date → meal; missing means lunch
	ProveDays      bool              // the calendar proves working days: no day limit (R4)
	Marks          map[string]Mark   // working-day calendar entries
	Holidays       map[string]string // date → name, for the company's state
	DeductOwnShare bool              // the employee's own payment reduces the taxable part in models A and B (R9)
	ChurchTaxBP    int64             // church tax on the flat tax; 0 with proof of non-membership
}

// Day is one meal day (Essenstag).
type Day struct {
	Date              string      `json:"date"`
	SelectedReceiptID int64       `json:"selectedReceiptId" doc:"explicit choice; 0 means automatic or combined"`
	ReceiptIDs        []int64     `json:"receiptIds" doc:"receipts making up the day's total"`
	Ignored           []int64     `json:"ignored" doc:"further receipts of the day that do not count"`
	Combined          bool        `json:"combined"`
	Meal              Meal        `json:"meal,omitempty" enum:"breakfast,lunch,dinner" doc:"missing in reports frozen before meals existed: lunch"`
	Total             money.Cents `json:"total"`
	Counted           bool        `json:"counted"`
	Allowance         money.Cents `json:"allowance"`
	TaxFree           money.Cents `json:"taxFree"`
	Taxable           money.Cents `json:"taxable"`
	Rules             []string    `json:"rules"`
	Warnings          []string    `json:"warnings" doc:"weekend, holiday, several_receipts, over_limit, not_working_day"`
	Holiday           string      `json:"holiday,omitempty"`
}

// Totals sum the counted days.
type Totals struct {
	Days        int         `json:"days"`
	WorkingDays int         `json:"workingDays" doc:"working days in the calendar; 0 without proof"`
	Receipts    money.Cents `json:"receipts" doc:"sum of the counted days' receipt totals"`
	Allowance   money.Cents `json:"allowance" doc:"payout to the employee"`
	TaxFree     money.Cents `json:"taxFree"`
	Taxable     money.Cents `json:"taxable"`
	FlatTax     money.Cents `json:"flatTax" doc:"model A: 25 % wage tax paid by the company"`
	Soli        money.Cents `json:"soli"`
	ChurchTax   money.Cents `json:"churchTax"`
	CompanyTax  money.Cents `json:"companyTax" doc:"flat tax + Soli + church tax"`
}

// Result is a computed month.
type Result struct {
	Month            string        `json:"month"`
	Model            TaxModel      `json:"model"`
	DayLimit         int           `json:"dayLimit" doc:"0 when working days are proven"`
	ProveDays        bool          `json:"proveDays"`
	Calendar         []CalendarDay `json:"calendar,omitempty" doc:"only when working days are proven"`
	OwnShareDeducted bool          `json:"ownShareDeducted" doc:"models A and B: the employee's own payment reduced the taxable part (R9)"`
	Values           *rates.Values `json:"values,omitempty"`
	Days             []Day         `json:"days"`
	Totals           Totals        `json:"totals"`
	Blockers         []string      `json:"blockers" doc:"values_missing"`
}

// Compute calculates a month. Receipts outside the month are ignored.
func Compute(in Input) Result {
	res := Result{Month: in.Month, Model: in.Model, DayLimit: in.DayLimit, ProveDays: in.ProveDays, OwnShareDeducted: in.ownShareOption(), Values: in.Values, Days: []Day{}, Blockers: []string{}}
	if res.DayLimit <= 0 {
		res.DayLimit = DefaultDayLimit
	}
	if in.Values == nil {
		res.Blockers = append(res.Blockers, "values_missing")
	}
	res.Days = mealDays(in)
	if in.ProveDays {
		res.DayLimit = 0
		res.Calendar = calendar(in.Month, in.Marks, in.Holidays)
		countWorking(res.Days, res.Calendar)
	} else {
		countBest(res.Days, res.DayLimit, in)
	}
	if in.Values != nil {
		for i := range res.Days {
			if res.Days[i].Counted {
				split(&res.Days[i], in, *in.Values)
			}
		}
	}
	res.Totals = sum(res.Days, in.Model, in.ChurchTaxBP)
	res.Totals.WorkingDays = workingDays(res.Calendar)
	return res
}

// mealDays groups receipts by date (R1). Per day the highest receipt counts,
// unless the employee selects another receipt or combines the day.
func mealDays(in Input) []Day {
	byDate := map[string][]Receipt{}
	for _, r := range in.Receipts {
		if len(r.Date) == 10 && r.Date[:7] == in.Month {
			byDate[r.Date] = append(byDate[r.Date], r)
		}
	}
	days := make([]Day, 0, len(byDate))
	for date, rs := range byDate {
		slices.SortFunc(rs, func(a, b Receipt) int {
			return cmp.Or(cmp.Compare(b.Total, a.Total), cmp.Compare(a.ID, b.ID))
		})
		d := Day{Date: date, ReceiptIDs: []int64{}, Ignored: []int64{}, Rules: []string{"R1"}, Warnings: dayWarnings(date, in.Holidays)}
		d.Holiday = in.Holidays[date]
		d.Meal = cmp.Or(in.Meals[date], Lunch)
		if len(rs) > 1 {
			d.Warnings = append(d.Warnings, "several_receipts")
		}
		chosen := 0
		for i, r := range rs {
			if r.ID == in.Selected[date] {
				chosen, d.SelectedReceiptID = i, r.ID
				break
			}
		}
		if d.SelectedReceiptID == 0 && in.Combined[date] && len(rs) > 1 {
			d.Combined = true
			for _, r := range rs {
				d.ReceiptIDs = append(d.ReceiptIDs, r.ID)
				d.Total += r.Total
			}
		} else {
			d.ReceiptIDs = append(d.ReceiptIDs, rs[chosen].ID)
			d.Total = rs[chosen].Total
			for i, r := range rs {
				if i != chosen {
					d.Ignored = append(d.Ignored, r.ID)
				}
			}
		}
		days = append(days, d)
	}
	slices.SortFunc(days, func(a, b Day) int { return cmp.Compare(a.Date, b.Date) })
	return days
}

func dayWarnings(date string, holidays map[string]string) []string {
	w := []string{}
	if t, err := time.Parse(time.DateOnly, date); err == nil && isWeekend(t) {
		w = append(w, "weekend")
	}
	if _, ok := holidays[date]; ok {
		w = append(w, "holiday")
	}
	return w
}

// countBest marks the limit days with the highest allowance as counted (R4);
// ties go to the smaller taxable part, the higher total, the earlier date.
func countBest(days []Day, limit int, in Input) {
	ranked := slices.Clone(days)
	if in.Values != nil {
		for i := range ranked {
			ranked[i].Allowance, ranked[i].Taxable = amounts(ranked[i], in, *in.Values)
		}
	}
	order := make([]int, len(days))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		x, y := ranked[a], ranked[b]
		return cmp.Or(cmp.Compare(y.Allowance, x.Allowance), cmp.Compare(x.Taxable, y.Taxable), cmp.Compare(y.Total, x.Total), cmp.Compare(x.Date, y.Date))
	})
	for rank, i := range order {
		if rank < limit {
			days[i].Counted = true
			days[i].Rules = append(days[i].Rules, "R4")
		} else {
			days[i].Warnings = append(days[i].Warnings, "over_limit")
		}
	}
}

// amounts returns the day's allowance and its taxable part.
func amounts(d Day, in Input, v rates.Values) (allowance, taxable money.Cents) {
	value := benefitValue(d.Meal, v)
	limit := value + v.TopUp
	if in.Model == ModelTaxFree {
		limit = v.TopUp
	}
	allowance = min(d.Total, limit)
	if in.Model == ModelTaxFree || in.DeductOwnShare {
		// R8/R9: the employee's own share covers the benefit value as far as it goes.
		value = max(0, value-(d.Total-allowance))
	}
	return allowance, min(allowance, value)
}

var modelRule = map[TaxModel]string{ModelFlat: "R6", ModelIndividual: "R7", ModelTaxFree: "R8"}

// split sets allowance, tax-free and taxable part of a counted day.
func split(d *Day, in Input, v rates.Values) {
	d.Allowance, d.Taxable = amounts(*d, in, v)
	d.TaxFree = d.Allowance - d.Taxable
	d.Rules = append(d.Rules, "R2", modelRule[in.Model])
	if in.ownShareOption() {
		d.Rules = append(d.Rules, "R9")
	}
}

// ownShareOption reports whether R9 applies; model C always deducts (R8).
func (in Input) ownShareOption() bool { return in.DeductOwnShare && in.Model != ModelTaxFree }

func sum(days []Day, model TaxModel, churchBP int64) Totals {
	var t Totals
	for _, d := range days {
		if !d.Counted {
			continue
		}
		t.Days++
		t.Receipts += d.Total
		t.Allowance += d.Allowance
		t.TaxFree += d.TaxFree
		t.Taxable += d.Taxable
	}
	if model == ModelFlat {
		t.FlatTax = money.FloorPercent(t.Taxable, flatTaxBP)
		t.Soli = money.FloorPercent(t.FlatTax, soliBP)
		t.ChurchTax = money.FloorPercent(t.FlatTax, churchBP)
		t.CompanyTax = t.FlatTax + t.Soli + t.ChurchTax
	}
	return t
}
