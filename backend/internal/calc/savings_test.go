package calc

import "testing"

func TestSimulateSavings_SuggestsCheaperSeasonAndWeekday(t *testing.T) {
	in := baseInput()
	in.MoveMonth = 3 // 繁忙期(高い) → 他の月は安くなるはず
	in.WeekdayPref = WeekdayPrefWeekendHoliday

	hints, err := SimulateSavings(in)
	if err != nil {
		t.Fatalf("SimulateSavings() error: %v", err)
	}
	if len(hints) == 0 {
		t.Fatal("SimulateSavings() returned no hints, want at least one (busy season + weekend should have cheaper alternatives)")
	}

	for i := 1; i < len(hints); i++ {
		if hints[i-1].SavingsAmount < hints[i].SavingsAmount {
			t.Errorf("hints not sorted by SavingsAmount descending at index %d: %+v", i, hints)
		}
	}
	for _, h := range hints {
		if h.SavingsAmount <= 0 {
			t.Errorf("hint has non-positive SavingsAmount: %+v", h)
		}
	}
}

func TestSimulateSavings_NoHintsWhenAlreadyOptimal(t *testing.T) {
	in := baseInput()
	in.MoveMonth = 7                    // 2人家族は閑散期(6-9月, 係数0.95)が最安
	in.WeekdayPref = WeekdayPrefWeekday // 平日(係数1.0)が最安

	hints, err := SimulateSavings(in)
	if err != nil {
		t.Fatalf("SimulateSavings() error: %v", err)
	}
	if len(hints) != 0 {
		t.Errorf("SimulateSavings() = %+v, want no hints when already on the cheapest season/weekday", hints)
	}
}
