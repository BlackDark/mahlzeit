-- +goose Up
-- With proof, every meal day on a working day counts (no 15-day limit).
ALTER TABLE months ADD COLUMN prove_working_days INTEGER NOT NULL DEFAULT 0 CHECK (prove_working_days IN (0, 1));

-- Working-day calendar entries; dates without one follow the weekday rule.
CREATE TABLE day_marks (
    employee_id INTEGER NOT NULL REFERENCES employees(id),
    date        TEXT NOT NULL,
    mark        TEXT NOT NULL CHECK (mark IN ('vacation', 'sick', 'off', 'worked')),
    PRIMARY KEY (employee_id, date)
);

-- +goose Down
SELECT 1;
