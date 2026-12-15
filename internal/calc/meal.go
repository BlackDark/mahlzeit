package calc

import (
	"github.com/blackdark/mahlzeit/internal/money"
	"github.com/blackdark/mahlzeit/internal/rates"
)

// Meal is the meal an allowance is granted for (R1).
type Meal string

// Meals; lunch is the default.
const (
	Breakfast Meal = "breakfast"
	Lunch     Meal = "lunch"
	Dinner    Meal = "dinner"
)

// Valid reports whether m is a known meal.
func (m Meal) Valid() bool { return m == Breakfast || m == Lunch || m == Dinner }

func benefitValue(m Meal, v rates.Values) money.Cents {
	switch m {
	case Breakfast:
		return v.Breakfast
	case Dinner:
		return v.Dinner
	default:
		return v.Lunch
	}
}
