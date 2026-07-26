package calc

import (
	"fmt"
	"math"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

// DistanceRate はkm数（呼び出し側で解決済み）から距離係数を返す。
// pricingconfig.DistanceBandsはUpperKM昇順である前提（pricingconfig側の
// テストTestDistanceBandsAreSortedAscendingで保証されている）。
//
// 500km超の100kmごとの端数処理（切り上げ/切り捨て）は仕様に明記がないため、
// バンド構造（「超えたら次の係数」）と整合する切り上げを採用する。
func DistanceRate(km float64) pricingconfig.Rate {
	for _, band := range pricingconfig.DistanceBands {
		if km <= band.UpperKM {
			return band.Rate
		}
	}
	last := pricingconfig.DistanceBands[len(pricingconfig.DistanceBands)-1]
	overKM := km - last.UpperKM
	steps := math.Ceil(overKM / pricingconfig.DistanceOverLimitStepKM)
	return pricingconfig.DistanceOverLimitBaseRate + pricingconfig.Rate(steps)*pricingconfig.DistanceOverLimitStepRate
}

// SeasonRate は世帯タイプと引越し月から繁忙期・閑散期・通常期係数を返す。
func SeasonRate(ht pricingconfig.HouseholdType, month int) (pricingconfig.Rate, error) {
	rates, ok := pricingconfig.BusySeasonRateTable[ht]
	if !ok {
		return 0, fmt.Errorf("calc: unknown household type %q", ht)
	}
	switch {
	case month == 3 || month == 4:
		return rates.MarchApril, nil
	case month >= 6 && month <= 9:
		return rates.JuneToSept, nil
	default:
		return rates.Normal, nil
	}
}

// WeekdayRateFor は曜日こだわりの分岐から曜日係数を返す。
func WeekdayRateFor(p WeekdayPreference) (pricingconfig.Rate, error) {
	switch p {
	case WeekdayPrefWeekendHoliday:
		return pricingconfig.WeekendHolidayRate, nil
	case WeekdayPrefWeekday, WeekdayPrefNoPreference:
		return pricingconfig.WeekdayRate, nil
	default:
		return 0, fmt.Errorf("calc: unknown weekday preference %q", p)
	}
}

// HouseholdMovingResult はカテゴリ結果に加え、大型・特殊引越し警告判定に
// 使う加算対象ポイントとモードを保持する。
type HouseholdMovingResult struct {
	CategoryResult
	LoadPoints       int
	HeavyLoadWarning bool
	Mode             pricingconfig.EstimateMode
}

// HouseholdMovingCost は引越し業者費用を計算する。savings.goのwhat-if
// 再計算からも直接呼ばれる、この計算の唯一の実装。
func HouseholdMovingCost(in Input) (HouseholdMovingResult, error) {
	base, ok := pricingconfig.HouseholdMovingBaseTable[in.HouseholdType]
	if !ok {
		return HouseholdMovingResult{}, fmt.Errorf("calc: unknown household type %q", in.HouseholdType)
	}
	resolved := ResolveChecklist(in.Checklist, in.FurnitureChoice)
	chargeablePoints := resolved.TotalPoints - base.FreeAllowance
	if chargeablePoints < 0 {
		chargeablePoints = 0
	}
	loadCharge := pricingconfig.Yen(chargeablePoints) * pricingconfig.LoadWeightUnitPrice

	seasonRate, err := SeasonRate(in.HouseholdType, in.MoveMonth)
	if err != nil {
		return HouseholdMovingResult{}, err
	}
	weekdayRate, err := WeekdayRateFor(in.WeekdayPref)
	if err != nil {
		return HouseholdMovingResult{}, err
	}
	distanceRate := DistanceRate(in.DistanceKM)

	baseAmount := float64(base.BaseFee+loadCharge) * float64(distanceRate) * float64(seasonRate) * float64(weekdayRate)

	mode := in.EstimateMode()
	bounds := pricingconfig.EstimateModeBoundsTable[mode]

	result := CategoryResult{Category: CategoryHouseholdMoving}
	result.addYenRange(pricingconfig.YenRange{
		Min: roundYen(baseAmount * float64(bounds.MinMultiplier)),
		Max: roundYen(baseAmount * float64(bounds.MaxMultiplier)),
	})
	result.addFixed(in.BuildingOrigin.Surcharge() + in.BuildingDest.Surcharge())
	result.addFixed(in.Options.Total())
	result.addFixed(resolved.DisassemblyFee)

	return HouseholdMovingResult{
		CategoryResult:   result,
		LoadPoints:       chargeablePoints,
		HeavyLoadWarning: chargeablePoints > pricingconfig.HeavyLoadWarningPointThreshold,
		Mode:             mode,
	}, nil
}
