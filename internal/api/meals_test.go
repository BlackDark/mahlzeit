package api

import "testing"

func TestSetMealRequiresLoginAndKnownMeal(t *testing.T) {
	s := newServer(t)
	c := s.client(t)
	choice := map[string]any{"date": "2026-09-15", "meal": "breakfast"}
	if st := c.do("POST", "/api/days/meal", choice, nil); st != 401 {
		t.Fatalf("anonymous meal: %d", st)
	}
	if st := c.do("POST", "/api/setup", map[string]any{"token": "setup-token", "username": "max", "name": "Max", "password": "correct horse battery"}, nil); st != 200 {
		t.Fatalf("setup: %d", st)
	}
	choice["meal"] = "brunch"
	if st := c.do("POST", "/api/days/meal", choice, nil); st != 422 {
		t.Fatalf("unknown meal: %d", st)
	}
}
