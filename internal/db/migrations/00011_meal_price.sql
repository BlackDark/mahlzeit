-- +goose Up
-- The meal's part of a receipt that also lists other items; NULL counts the total.
ALTER TABLE receipts ADD COLUMN meal_price INTEGER CHECK (meal_price IS NULL OR (meal_price > 0 AND meal_price <= total));
-- On: the reader also suggests the meal price, and the check screen asks for it.
ALTER TABLE employees ADD COLUMN read_meal_price INTEGER NOT NULL DEFAULT 0 CHECK (read_meal_price IN (0, 1));

-- +goose Down
SELECT 1;
