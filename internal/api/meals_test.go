package api

import "testing"

func TestSetMealRequiresLoginAndKnownMeal(t *testing.T) {
	s := newServer(t)
	c := s.client(t)
	choice := map[string]any{"date": "2026-09-15", "meal": "breakfast"}
	if st := c.do("POST", "/api/days/meal", choice, nil); st != 401 {
		t.Fatalf("anonymous meal: %d", st)
	}
	c.setup()
	choice["meal"] = "brunch"
	if st := c.do("POST", "/api/days/meal", choice, nil); st != 422 {
		t.Fatalf("unknown meal: %d", st)
	}
}
