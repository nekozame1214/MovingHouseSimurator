package calc

import (
	"fmt"
	"math"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

// OldResidenceCost は現住居解約費用を計算する。中途解約違約金は分岐、
// 原状回復費用は居住年数による経年劣化調整式（自然変動）、ペット・喫煙は
// 該当時のみ自然変動として加算する。
func OldResidenceCost(in Input) (CategoryResult, error) {
	penaltyRange, ok := pricingconfig.PenaltyMultiplierRange[in.Penalty]
	if !ok {
		return CategoryResult{}, fmt.Errorf("calc: unknown penalty option %q", in.Penalty)
	}
	if in.Penalty != pricingconfig.PenaltyNone && in.OldRent <= 0 {
		return CategoryResult{}, fmt.Errorf("calc: old_rent is required when penalty option is %q", in.Penalty)
	}
	restorationBase, ok := pricingconfig.RestorationCostTable[in.HouseholdType]
	if !ok {
		return CategoryResult{}, fmt.Errorf("calc: unknown household type %q", in.HouseholdType)
	}

	years := pricingconfig.DefaultResidenceYears
	if in.ResidenceYears != nil {
		years = *in.ResidenceYears
	}
	factor := math.Max(0, float64(pricingconfig.RestorationUsefulLifeYears-years)/float64(pricingconfig.RestorationUsefulLifeYears))

	result := CategoryResult{Category: CategoryOldResidence}
	result.addRateOfBase(in.OldRent, penaltyRange)
	result.addYenRange(pricingconfig.YenRange{
		Min: restorationBase.FixedFloor.Min + roundYen(float64(restorationBase.Depreciable.Min)*factor),
		Max: restorationBase.FixedFloor.Max + roundYen(float64(restorationBase.Depreciable.Max)*factor),
	})
	if in.HasPet {
		result.addYenRange(pricingconfig.PetSurchargeRange)
	}
	if in.IsSmoker {
		result.addYenRange(pricingconfig.SmokingSurchargeRange)
	}
	return result, nil
}
