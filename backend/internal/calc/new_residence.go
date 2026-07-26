package calc

import (
	"fmt"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

// NewResidenceCost は新居契約費用を計算する。敷金・前家賃は家賃倍率の
// 固定値、礼金・保証会社は分岐、仲介手数料・火災保険・鍵交換代は
// 常に自然変動として扱う。
func NewResidenceCost(in Input) (CategoryResult, error) {
	if in.NewRent <= 0 {
		return CategoryResult{}, fmt.Errorf("calc: new_rent must be positive")
	}
	keyMoneyRange, ok := pricingconfig.KeyMoneyMultiplierRange[in.KeyMoney]
	if !ok {
		return CategoryResult{}, fmt.Errorf("calc: unknown key_money option %q", in.KeyMoney)
	}
	guarantorRange, ok := pricingconfig.GuarantorMultiplierRange[in.Guarantor]
	if !ok {
		return CategoryResult{}, fmt.Errorf("calc: unknown guarantor option %q", in.Guarantor)
	}

	result := CategoryResult{Category: CategoryNewResidence}
	result.addRateOfBase(in.NewRent, pricingconfig.FixedRate(pricingconfig.DepositMultiplier))
	result.addRateOfBase(in.NewRent, pricingconfig.FixedRate(pricingconfig.AdvanceRentMultiplier))
	result.addRateOfBase(in.NewRent, keyMoneyRange)
	result.addRateOfBase(in.NewRent, guarantorRange)
	result.addRateOfBase(in.NewRent, pricingconfig.BrokerageFeeMultiplierRange)
	result.addYenRange(pricingconfig.FireInsuranceCostRange)
	result.addYenRange(pricingconfig.KeyReplacementCostRange)
	return result, nil
}
