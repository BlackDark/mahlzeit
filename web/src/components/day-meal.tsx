import { useMutation, useQuery } from "@tanstack/react-query";
import { getSettingsOptions, setDayMealMutation } from "@/api/gen/@tanstack/react-query.gen";
import type { Day, Month } from "@/api/gen/types.gen";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { formatDate } from "@/lib/format";
import { m } from "@/paraglide/messages";

type Meal = NonNullable<Day["meal"]>;

const meals: Meal[] = ["breakfast", "lunch", "dinner"];
const mealText = (meal: Meal) =>
  ({ breakfast: m.meal_breakfast(), lunch: m.meal_lunch(), dinner: m.meal_dinner() })[meal];

/** The day's meal: selectable in an open month when the settings allow it. */
export function DayMeal({
  day: d,
  editable,
  onSuccess,
}: {
  day: Day;
  editable: boolean;
  onSuccess: (m: Month) => void;
}) {
  const settings = useQuery(getSettingsOptions());
  const set = useMutation({ ...setDayMealMutation(), onSuccess });
  // Reports frozen before meals existed carry none: they were lunch.
  const meal = d.meal ?? "lunch";
  if (!editable) return meal === "lunch" ? null : <span>{mealText(meal)}</span>;
  if (!settings.data?.mealChoice) return null;
  return (
    <NativeSelect
      aria-label={m.meal_on({ date: formatDate(d.date) })}
      value={meal}
      disabled={set.isPending}
      onChange={(e) => set.mutate({ body: { date: d.date, meal: e.target.value as Meal } })}
      size="sm"
      className="ml-auto"
    >
      {meals.map((x) => (
        <NativeSelectOption key={x} value={x}>
          {mealText(x)}
        </NativeSelectOption>
      ))}
    </NativeSelect>
  );
}
