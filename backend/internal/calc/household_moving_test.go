package calc

import (
	"math"
	"testing"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

const rateEpsilon = 1e-9

func TestDistanceRate_Bands(t *testing.T) {
	cases := []struct {
		km   float64
		want pricingconfig.Rate
	}{
		{km: 0, want: 1.0},
		{km: 15, want: 1.15},
		{km: 20, want: 1.15},
		{km: 21, want: 1.2},
		{km: 500, want: 1.6},
		{km: 550, want: 1.68}, // 50km超過→切り上げで1ステップ分(+0.08)
		{km: 600, want: 1.68}, // 100km超過ちょうど→1ステップ分
		{km: 650, want: 1.76}, // 150km超過→切り上げで2ステップ分
	}
	for _, c := range cases {
		// Rateはfloat64ベースのため、浮動小数点誤差を許容して比較する。
		if got := DistanceRate(c.km); math.Abs(float64(got-c.want)) > rateEpsilon {
			t.Errorf("DistanceRate(%v) = %v, want %v", c.km, got, c.want)
		}
	}
}

func TestSeasonRate(t *testing.T) {
	rates := pricingconfig.BusySeasonRateTable[pricingconfig.HouseholdFamily2]
	cases := []struct {
		month int
		want  pricingconfig.Rate
	}{
		{month: 3, want: rates.MarchApril},
		{month: 4, want: rates.MarchApril},
		{month: 7, want: rates.JuneToSept},
		{month: 11, want: rates.Normal},
	}
	for _, c := range cases {
		got, err := SeasonRate(pricingconfig.HouseholdFamily2, c.month)
		if err != nil {
			t.Fatalf("SeasonRate(%d) error: %v", c.month, err)
		}
		if got != c.want {
			t.Errorf("SeasonRate(%d) = %v, want %v", c.month, got, c.want)
		}
	}
}

func TestWeekdayRateFor(t *testing.T) {
	if got, _ := WeekdayRateFor(WeekdayPrefWeekendHoliday); got != pricingconfig.WeekendHolidayRate {
		t.Errorf("WeekdayRateFor(weekend_holiday) = %v, want %v", got, pricingconfig.WeekendHolidayRate)
	}
	if got, _ := WeekdayRateFor(WeekdayPrefWeekday); got != pricingconfig.WeekdayRate {
		t.Errorf("WeekdayRateFor(weekday) = %v, want %v", got, pricingconfig.WeekdayRate)
	}
	if got, _ := WeekdayRateFor(WeekdayPrefNoPreference); got != pricingconfig.WeekdayRate {
		t.Errorf("WeekdayRateFor(no_preference) = %v, want %v", got, pricingconfig.WeekdayRate)
	}
}

func TestHouseholdMovingCost_SimpleModeMatchesFormula(t *testing.T) {
	in := baseInput() // family2, distance10km(->1.15), month10(->Normal), weekday(->1.0), no checklist/options

	got, err := HouseholdMovingCost(in)
	if err != nil {
		t.Fatalf("HouseholdMovingCost() error: %v", err)
	}

	base := pricingconfig.HouseholdMovingBaseTable[pricingconfig.HouseholdFamily2]
	seasonRate, _ := SeasonRate(pricingconfig.HouseholdFamily2, in.MoveMonth)
	weekdayRate, _ := WeekdayRateFor(in.WeekdayPref)
	distanceRate := DistanceRate(in.DistanceKM)
	baseAmount := float64(base.BaseFee) * float64(distanceRate) * float64(seasonRate) * float64(weekdayRate)
	bounds := pricingconfig.EstimateModeBoundsTable[pricingconfig.ModeSimple]

	wantMin := roundYen(baseAmount * float64(bounds.MinMultiplier))
	wantMax := roundYen(baseAmount * float64(bounds.MaxMultiplier))

	if rng := got.Range(); rng.Min != wantMin || rng.Max != wantMax {
		t.Errorf("Range() = %+v, want {%d, %d}", rng, wantMin, wantMax)
	}
	if got.Mode != pricingconfig.ModeSimple {
		t.Errorf("Mode = %v, want simple", got.Mode)
	}
	if got.LoadPoints != 0 {
		t.Errorf("LoadPoints = %d, want 0 (empty checklist, within free allowance)", got.LoadPoints)
	}
}

func TestHouseholdMovingCost_DetailedModeIsNarrowerRange(t *testing.T) {
	simple := baseInput()
	detailed := baseInput()
	detailed.Options.Packing = true // ステップ2に1項目入力 → detailedモード

	simpleResult, err := HouseholdMovingCost(simple)
	if err != nil {
		t.Fatalf("HouseholdMovingCost(simple) error: %v", err)
	}
	detailedResult, err := HouseholdMovingCost(detailed)
	if err != nil {
		t.Fatalf("HouseholdMovingCost(detailed) error: %v", err)
	}

	if detailedResult.Mode != pricingconfig.ModeDetailed {
		t.Errorf("Mode = %v, want detailed", detailedResult.Mode)
	}
	simpleWidth := simpleResult.Range().Max - simpleResult.Range().Min
	detailedWidth := detailedResult.Range().Max - detailedResult.Range().Min
	if detailedWidth >= simpleWidth {
		t.Errorf("detailed range width (%d) should be narrower than simple (%d)", detailedWidth, simpleWidth)
	}
}

func TestHouseholdMovingCost_HeavyLoadWarning(t *testing.T) {
	in := baseInput()
	in.FurnitureChoice = FurnitureChoiceBring
	in.Checklist = map[pricingconfig.FurnitureItemKey]int{
		pricingconfig.ItemOtherLarge:     10, // 4pt×10 = 40pt
		pricingconfig.ItemCardboardBox10: 20, // 2pt×20 = 40pt
	}

	got, err := HouseholdMovingCost(in)
	if err != nil {
		t.Fatalf("HouseholdMovingCost() error: %v", err)
	}

	freeAllowance := pricingconfig.HouseholdMovingBaseTable[pricingconfig.HouseholdFamily2].FreeAllowance
	wantPoints := (40 + 40) - freeAllowance
	if got.LoadPoints != wantPoints {
		t.Errorf("LoadPoints = %d, want %d", got.LoadPoints, wantPoints)
	}
	if !got.HeavyLoadWarning {
		t.Error("HeavyLoadWarning = false, want true (points exceed threshold)")
	}
}

func TestHouseholdMovingCost_BuildingSurchargeAppliesToBothSides(t *testing.T) {
	withSurcharge := baseInput()
	withSurcharge.BuildingOrigin = &BuildingCondition{Floor: 3, HasElevator: false}
	withSurcharge.BuildingDest = &BuildingCondition{Floor: 5, HasElevator: false}

	base, err := HouseholdMovingCost(baseInput())
	if err != nil {
		t.Fatalf("HouseholdMovingCost() error: %v", err)
	}
	surcharged, err := HouseholdMovingCost(withSurcharge)
	if err != nil {
		t.Fatalf("HouseholdMovingCost() error: %v", err)
	}

	wantDiff := 2 * pricingconfig.BuildingNoElevatorSurcharge
	if diff := surcharged.Fixed - base.Fixed; diff != wantDiff {
		t.Errorf("Fixed diff = %d, want %d (surcharge applied to both origin and dest)", diff, wantDiff)
	}
}
