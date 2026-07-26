package calc

import (
	"fmt"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

// InfrastructureCost はインフラ切替費用を計算する。インターネット回線は
// 分岐（移転/新規）、電気・ガス・水道は分岐なしの自然変動レンジ。
func InfrastructureCost(in Input) (CategoryResult, error) {
	result := CategoryResult{Category: CategoryInfrastructure}
	switch in.InternetLine {
	case InternetLineTransfer:
		result.addYenRange(pricingconfig.LineTransferCostRange)
	case InternetLineNewInstall:
		result.addYenRange(pricingconfig.LineNewInstallCostRange)
	default:
		return CategoryResult{}, fmt.Errorf("calc: unknown internet_line option %q", in.InternetLine)
	}
	result.addYenRange(pricingconfig.UtilitiesSwitchCostRange)
	return result, nil
}
