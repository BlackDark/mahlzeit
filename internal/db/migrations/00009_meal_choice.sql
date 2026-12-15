-- +goose Up
-- Off: every allowance is for lunch and day_meals is ignored.
ALTER TABLE employees ADD COLUMN meal_choice INTEGER NOT NULL DEFAULT 0 CHECK (meal_choice IN (0, 1));

-- Dates whose allowance is for breakfast or dinner instead of lunch.
CREATE TABLE day_meals (
    employee_id INTEGER NOT NULL REFERENCES employees(id),
    date        TEXT NOT NULL,
    meal        TEXT NOT NULL CHECK (meal IN ('breakfast', 'dinner')),
    PRIMARY KEY (employee_id, date)
);

-- +goose Down
SELECT 1;
