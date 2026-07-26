package calc

import "testing"

func TestCalculate_AggregatesAllCategories(t *testing.T) {
	in := baseInput()

	result, err := Calculate(in)
	if err != nil {
		t.Fatalf("Calculate() error: %v", err)
	}

	wantCenter := result.NewResidence.Center() +
		result.OldResidence.Center() +
		result.HouseholdMoving.Center() +
		result.Furniture.Center() +
		result.Infrastructure.Center()
	if result.Center != wantCenter {
		t.Errorf("Center = %d, want %d (sum of category centers)", result.Center, wantCenter)
	}

	wantMin := result.NewResidence.Range().Min +
		result.OldResidence.Range().Min +
		result.HouseholdMoving.Range().Min +
		result.Furniture.Range().Min +
		result.Infrastructure.Range().Min
	wantMax := result.NewResidence.Range().Max +
		result.OldResidence.Range().Max +
		result.HouseholdMoving.Range().Max +
		result.Furniture.Range().Max +
		result.Infrastructure.Range().Max
	if result.Range.Min != wantMin || result.Range.Max != wantMax {
		t.Errorf("Range = %+v, want {%d, %d}", result.Range, wantMin, wantMax)
	}

	if result.Range.Min > result.Center || result.Center > result.Range.Max {
		t.Errorf("Center (%d) should fall within Range %+v", result.Center, result.Range)
	}
}

func TestCalculate_PropagatesCategoryError(t *testing.T) {
	in := baseInput()
	in.NewRent = 0 // NewResidenceCostがエラーを返す条件

	if _, err := Calculate(in); err == nil {
		t.Error("Calculate() should propagate an error from a failing category")
	}
}
