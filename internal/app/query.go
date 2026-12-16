package app

import (
	"context"
	"database/sql"
)

type querier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

// queryAll runs a query and scans every row. The rows are closed on return:
// the database has a single connection, so an open result blocks the next query.
func queryAll[T any](ctx context.Context, q querier, scan func(*sql.Rows) (T, error), query string, args ...any) ([]T, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// queryDays maps the dates of a month to a value. The query selects date and
// value, and takes the employee and a date pattern.
func queryDays[V any](ctx context.Context, q querier, query string, employeeID int64, month string) (map[string]V, error) {
	days := map[string]V{}
	_, err := queryAll(ctx, q, func(rows *sql.Rows) (struct{}, error) {
		var date string
		var v V
		err := rows.Scan(&date, &v)
		days[date] = v
		return struct{}{}, err
	}, query, employeeID, month+"-%")
	return days, err
}
