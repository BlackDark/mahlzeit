package calc

import (
	"slices"
	"testing"

	"github.com/blackdark/mahlzeit/internal/holidays"
)

func TestProvenWorkingDays(t *testing.T) {
	days := []int{5, 6, 7, 8, 9, 10, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 26, 27, 28, 29, 30}
	in := Input{Month: "2026-10", Model: ModelFlat, Values: v2026, Receipts: receiptsOn(dates("2026-10", days...), 900),
		Marks:    map[string]Mark{"2026-10-10": Worked, "2026-10-26": Vacation, "2026-10-27": Sick, "2026-10-28": Off},
		Holidays: holidays.Year("BW", 2026)}

	limited := Compute(in)
	if limited.Totals.Days != 15 || limited.DayLimit != 15 || limited.ProveDays || len(limited.Calendar) != 0 || limited.Totals.WorkingDays != 0 {
		t.Fatalf("without proof = %+v", limited)
	}

	in.ProveDays = true
	res := Compute(in)
	// 22 weekdays, no weekday holiday; one Saturday worked, three days absent.
	if res.DayLimit != 0 || !res.ProveDays || len(res.Calendar) != 31 || res.Totals.WorkingDays != 20 {
		t.Fatalf("limit %d, prove %v, calendar %d, working %d", res.DayLimit, res.ProveDays, len(res.Calendar), res.Totals.WorkingDays)
	}
	if res.Totals.Days != 18 || res.Totals.Allowance != 18*767 {
		t.Errorf("totals = %+v", res.Totals)
	}
	notWorking := []string{"2026-10-17", "2026-10-26", "2026-10-27", "2026-10-28"}
	for _, d := range res.Days {
		excluded := slices.Contains(notWorking, d.Date)
		if d.Counted == excluded || excluded != slices.Contains(d.Warnings, "not_working_day") {
			t.Errorf("%s counted = %v, warnings %v", d.Date, d.Counted, d.Warnings)
		}
	}
}

func TestWorkingDayRule(t *testing.T) {
	for _, tt := range []struct {
		name, date string
		mark       Mark
		working    bool
	}{
		{"weekday", "2026-12-01", "", true},
		{"weekday off", "2026-12-01", Off, false},
		{"Sunday", "2026-12-06", "", false},
		{"Sunday worked", "2026-12-06", Worked, true},
		{"weekday holiday", "2026-12-25", "", false},
		{"weekday holiday worked", "2026-12-25", Worked, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := Compute(Input{Month: "2026-12", Model: ModelFlat, Values: v2026, ProveDays: true,
				Receipts: []Receipt{{ID: 1, Date: tt.date, Total: 900}},
				Marks:    map[string]Mark{tt.date: tt.mark}, Holidays: holidays.Year("BW", 2026)})
			if res.Days[0].Counted != tt.working {
				t.Errorf("counted = %v, want %v", res.Days[0].Counted, tt.working)
			}
		})
	}
}
