package calc

import "time"

// Mark is the employee's entry for a date in the working-day calendar.
type Mark string

// Marks; a date without one is a working day from Monday to Friday unless
// it is a public holiday.
const (
	Vacation Mark = "vacation"
	Sick     Mark = "sick"
	Off      Mark = "off"
	Worked   Mark = "worked"
)

// Valid reports whether m is a known mark.
func (m Mark) Valid() bool { return m == Vacation || m == Sick || m == Off || m == Worked }

// CalendarDay is one date of the working-day calendar.
type CalendarDay struct {
	Date    string `json:"date"`
	Mark    Mark   `json:"mark" enum:"vacation,sick,off,worked," doc:"empty: no entry"`
	Working bool   `json:"working"`
	Holiday string `json:"holiday,omitempty"`
}

// calendar lists every date of the month with its working-day status (R4).
func calendar(month string, marks map[string]Mark, holidays map[string]string) []CalendarDay {
	first, err := time.Parse("2006-01", month)
	if err != nil {
		return nil
	}
	var out []CalendarDay
	for t := first; t.Month() == first.Month(); t = t.AddDate(0, 0, 1) {
		date := t.Format(time.DateOnly)
		c := CalendarDay{Date: date, Mark: marks[date], Holiday: holidays[date]}
		switch c.Mark {
		case Worked:
			c.Working = true
		case Vacation, Sick, Off:
		default:
			c.Working = !isWeekend(t) && c.Holiday == ""
		}
		out = append(out, c)
	}
	return out
}

func isWeekend(t time.Time) bool {
	return t.Weekday() == time.Saturday || t.Weekday() == time.Sunday
}

// countWorking counts every meal day on a proven working day (R4).
func countWorking(days []Day, cal []CalendarDay) {
	working := map[string]bool{}
	for _, c := range cal {
		working[c.Date] = c.Working
	}
	for i := range days {
		if working[days[i].Date] {
			days[i].Counted = true
			days[i].Rules = append(days[i].Rules, "R4")
		} else {
			days[i].Warnings = append(days[i].Warnings, "not_working_day")
		}
	}
}

func workingDays(cal []CalendarDay) int {
	n := 0
	for _, c := range cal {
		if c.Working {
			n++
		}
	}
	return n
}
