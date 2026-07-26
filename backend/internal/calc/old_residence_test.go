package calc

import (
	"testing"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

// TestOldResidenceCost_DefaultResidenceYearsMatchesSpecCheck は、
// アプリ仕様v6の検算（2人家族・居住3年・ペット/喫煙なしで原状回復費用
// 150,000円〜250,000円）と一致することを確認する。
func TestOldResidenceCost_DefaultResidenceYearsMatchesSpecCheck(t *testing.T) {
	in := baseInput() // HouseholdFamily2, ResidenceYearsは未設定(nil)=デフォルト3年

	result, err := OldResidenceCost(in)
	if err != nil {
		t.Fatalf("OldResidenceCost() error: %v", err)
	}

	rng := result.Range()
	if rng.Min != 150000 || rng.Max != 250000 {
		t.Errorf("Range() = %+v, want {150000, 250000} (spec-verified 3yr default check)", rng)
	}
}

func TestOldResidenceCost_LongerResidenceReducesRestorationCost(t *testing.T) {
	years := 6
	in := baseInput()
	in.ResidenceYears = &years

	result, err := OldResidenceCost(in)
	if err != nil {
		t.Fatalf("OldResidenceCost() error: %v", err)
	}

	restorationBase := pricingconfig.RestorationCostTable[pricingconfig.HouseholdFamily2]
	rng := result.Range()

	// 居住6年(耐用年数)では経年劣化調整対象が0になり、固定下限だけが残る。
	if rng.Min != restorationBase.FixedFloor.Min || rng.Max != restorationBase.FixedFloor.Max {
		t.Errorf("Range() at 6yrs = %+v, want fixed floor only %+v", rng, restorationBase.FixedFloor)
	}
	if rng.Min <= 0 {
		t.Error("restoration cost at useful-life boundary should not drop to 0 (fixed floor must remain)")
	}
}

func TestOldResidenceCost_PetAndSmokingAddSurcharge(t *testing.T) {
	withoutSurcharge := baseInput()
	withSurcharge := baseInput()
	withSurcharge.HasPet = true
	withSurcharge.IsSmoker = true

	base, err := OldResidenceCost(withoutSurcharge)
	if err != nil {
		t.Fatalf("OldResidenceCost() error: %v", err)
	}
	surcharged, err := OldResidenceCost(withSurcharge)
	if err != nil {
		t.Fatalf("OldResidenceCost() error: %v", err)
	}

	if surcharged.Range().Min <= base.Range().Min {
		t.Errorf("pet+smoking surcharge did not increase lower bound: base=%+v surcharged=%+v", base.Range(), surcharged.Range())
	}
}

func TestOldResidenceCost_PenaltyRequiresOldRent(t *testing.T) {
	in := baseInput()
	in.Penalty = pricingconfig.PenaltyOneMonth
	in.OldRent = 0

	if _, err := OldResidenceCost(in); err == nil {
		t.Error("OldResidenceCost() with penalty set but old_rent=0 should return an error")
	}
}
