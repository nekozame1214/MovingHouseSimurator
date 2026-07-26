package calc

import (
	"testing"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

func TestFurnitureCost_Bring(t *testing.T) {
	in := baseInput()
	in.FurnitureChoice = FurnitureChoiceBring

	result, err := FurnitureCost(in)
	if err != nil {
		t.Fatalf("FurnitureCost() error: %v", err)
	}
	if r := result.Range(); r.Min != 0 || r.Max != 0 {
		t.Errorf("Range() = %+v, want {0,0} for bring", r)
	}
}

func TestFurnitureCost_PurchaseNewRequiresBudgetLevel(t *testing.T) {
	in := baseInput()
	in.FurnitureChoice = FurnitureChoicePurchaseNew
	in.BudgetLevel = nil

	if _, err := FurnitureCost(in); err == nil {
		t.Error("FurnitureCost() with purchase_new and nil BudgetLevel should return an error")
	}
}

func TestFurnitureCost_PurchaseNewMatchesTable(t *testing.T) {
	standard := pricingconfig.BudgetStandard
	in := baseInput()
	in.FurnitureChoice = FurnitureChoicePurchaseNew
	in.BudgetLevel = &standard

	result, err := FurnitureCost(in)
	if err != nil {
		t.Fatalf("FurnitureCost() error: %v", err)
	}

	want := pricingconfig.FurniturePurchaseCostTable[pricingconfig.HouseholdFamily2].Standard
	if got := result.Range(); got != want {
		t.Errorf("Range() = %+v, want %+v", got, want)
	}
}
