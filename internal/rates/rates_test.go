package rates

import "testing"

func TestEmbeddedTable(t *testing.T) {
	tab, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []Values{
		{Year: 2026, Breakfast: 237, Lunch: 457, Dinner: 457, TopUp: 310},
		{Year: 2027, Breakfast: 243, Lunch: 470, Dinner: 470, TopUp: 310},
	} {
		got := tab[want.Year]
		got.Source = ""
		if got != want {
			t.Errorf("%d = %+v, want %+v", want.Year, got, want)
		}
	}
}

func TestRejectsBadRows(t *testing.T) {
	header := "year,breakfast_cents,lunch_cents,dinner_cents,top_up_cents,source\n"
	for name, body := range map[string]string{
		"bad year":   "20x6,1,1,1,1,s\n",
		"zero":       "2026,0,457,457,310,s\n",
		"no source":  "2026,237,457,457,310,\n",
		"duplicate":  "2026,237,457,457,310,s\n2026,237,457,457,310,s\n",
		"bad header": "",
	} {
		src := header + body
		if name == "bad header" {
			src = "year,lunch\n2026,457\n"
		}
		if _, err := parse(src); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
