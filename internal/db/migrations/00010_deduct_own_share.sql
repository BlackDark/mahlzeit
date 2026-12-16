-- +goose Up
-- On: the employee's own payment reduces the taxable part in models A and B.
ALTER TABLE employees ADD COLUMN deduct_own_share INTEGER NOT NULL DEFAULT 1 CHECK (deduct_own_share IN (0, 1));

-- +goose Down
SELECT 1;
