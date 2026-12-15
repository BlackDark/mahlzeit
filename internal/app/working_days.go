package app

import (
	"context"
	"database/sql"

	"github.com/blackdark/mahlzeit/internal/calc"
)

func loadWorkingDayProof(ctx context.Context, q querier, employeeID int64, in *calc.Input) error {
	err := q.QueryRowContext(ctx, `SELECT prove_working_days FROM months WHERE employee_id = ? AND month = ?`, employeeID, in.Month).Scan(&in.ProveDays)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	in.Marks = map[string]calc.Mark{}
	rows, err := q.QueryContext(ctx, `SELECT date, mark FROM day_marks WHERE employee_id = ? AND date LIKE ?`, employeeID, in.Month+"-%")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var date string
		var mark calc.Mark
		if err := rows.Scan(&date, &mark); err != nil {
			return err
		}
		in.Marks[date] = mark
	}
	return rows.Err()
}

// SetProveDays switches an open month between the 15-day limit and proven
// working days.
func (a *App) SetProveDays(ctx context.Context, u *User, month string, prove bool) (*Month, error) {
	if err := validMonth(month); err != nil {
		return nil, err
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		if err := monthOpen(ctx, tx, u.EmployeeID, month); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO months(employee_id, month, status, prove_working_days) VALUES (?, ?, 'open', ?)
			ON CONFLICT(employee_id, month) DO UPDATE SET prove_working_days = excluded.prove_working_days`, u.EmployeeID, month, prove); err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, "month", u.EmployeeID, "prove_days", "", map[string]any{"month": month, "prove": prove})
	})
	if err != nil {
		return nil, err
	}
	return a.GetMonth(ctx, u, month)
}

// SetMark sets a date's working-day calendar entry, or clears it ("").
func (a *App) SetMark(ctx context.Context, u *User, date string, mark calc.Mark) (*Month, error) {
	if err := validDate(date); err != nil {
		return nil, err
	}
	if mark != "" && !mark.Valid() {
		return nil, Invalid("day.mark", "the mark must be vacation, sick, off, worked or empty")
	}
	err := a.tx(ctx, func(tx *sql.Tx) error {
		if err := monthOpen(ctx, tx, u.EmployeeID, date[:7]); err != nil {
			return err
		}
		var err error
		if mark == "" {
			_, err = tx.ExecContext(ctx, `DELETE FROM day_marks WHERE employee_id = ? AND date = ?`, u.EmployeeID, date)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO day_marks(employee_id, date, mark) VALUES (?, ?, ?) ON CONFLICT(employee_id, date) DO UPDATE SET mark = excluded.mark`, u.EmployeeID, date, mark)
		}
		if err != nil {
			return err
		}
		return a.audit(ctx, tx, u.ID, "day", u.EmployeeID, "mark", "", map[string]any{"date": date, "mark": mark})
	})
	if err != nil {
		return nil, err
	}
	return a.GetMonth(ctx, u, date[:7])
}
