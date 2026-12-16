package api

import (
	"testing"

	"github.com/blackdark/mahlzeit/internal/app"
)

func TestWorkingDayProofRequiresLoginAndValidMark(t *testing.T) {
	s := newServer(t)
	c := s.client(t)
	prove := map[string]any{"prove": true}
	mark := map[string]any{"date": "2026-09-15", "mark": "vacation"}
	if st := c.do("POST", "/api/months/2026-09/prove-days", prove, nil); st != 401 {
		t.Fatalf("anonymous proof: %d", st)
	}
	if st := c.do("POST", "/api/days/mark", mark, nil); st != 401 {
		t.Fatalf("anonymous mark: %d", st)
	}
	c.setup()
	var m app.Month
	if st := c.do("POST", "/api/months/2026-09/prove-days", prove, &m); st != 200 || !m.Result.ProveDays || m.Result.Totals.WorkingDays != 22 {
		t.Fatalf("proof: %d %+v", st, m.Result)
	}
	if st := c.do("POST", "/api/days/mark", mark, &m); st != 200 || m.Result.Totals.WorkingDays != 21 {
		t.Fatalf("mark: %d %+v", st, m.Result)
	}
	mark["mark"] = "holiday"
	if st := c.do("POST", "/api/days/mark", mark, nil); st != 422 {
		t.Fatalf("unknown mark: %d", st)
	}
}
