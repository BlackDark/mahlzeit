package app

import (
	"context"
	"database/sql"

	"github.com/blackdark/mahlzeit/internal/calc"
)

// SetMeal sets the meal a date's allowance is for; lunch is the default.
func (a *App) SetMeal(ctx context.Context, u *User, date string, meal calc.Meal) (*Month, error) {
	if err := validDate(date); err != nil {
		return nil, err
	}
	if !meal.Valid() {
		return nil, Invalid("day.meal", "the meal must be breakfast, lunch or dinner")
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		if err := monthOpen(ctx, tx, u.EmployeeID, date[:7]); err != nil {
			return err
		}
		s, err := a.loadSettings(ctx, tx, u.EmployeeID)
		if err != nil {
			return err
		}
		if !s.MealChoice {
			return Invalid("day.meal_choice_off", "switch on the meal choice in the settings first")
		}
		if meal == calc.Lunch {
			_, err = tx.ExecContext(ctx, `DELETE FROM day_meals WHERE employee_id = ? AND date = ?`, u.EmployeeID, date)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO day_meals(employee_id, date, meal) VALUES (?, ?, ?) ON CONFLICT(employee_id, date) DO UPDATE SET meal = excluded.meal`, u.EmployeeID, date, meal)
		}
		if err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, "day", u.EmployeeID, "meal", "", map[string]any{"date": date, "meal": meal})
	})
	if err != nil {
		return nil, err
	}
	return a.GetMonth(ctx, u, date[:7])
}
