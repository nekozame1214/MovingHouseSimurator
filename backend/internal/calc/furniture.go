package calc

import (
	"fmt"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

// FurnitureCost は家具・家電費用を計算する。持参する場合は0円（分解組立
// 費用はhousehold_moving.go側で計上済み）、新規購入する場合は世帯タイプ×
// 予算感の自然変動レンジを計上する。
func FurnitureCost(in Input) (CategoryResult, error) {
	result := CategoryResult{Category: CategoryFurniture}
	switch in.FurnitureChoice {
	case FurnitureChoiceBring:
		return result, nil
	case FurnitureChoicePurchaseNew:
		if in.BudgetLevel == nil {
			return CategoryResult{}, fmt.Errorf("calc: budget_level is required when furniture_choice is purchase_new")
		}
		table, ok := pricingconfig.FurniturePurchaseCostTable[in.HouseholdType]
		if !ok {
			return CategoryResult{}, fmt.Errorf("calc: unknown household type %q", in.HouseholdType)
		}
		r, ok := table.ForLevel(*in.BudgetLevel)
		if !ok {
			return CategoryResult{}, fmt.Errorf("calc: unknown budget level %q", *in.BudgetLevel)
		}
		result.addYenRange(r)
		return result, nil
	default:
		return CategoryResult{}, fmt.Errorf("calc: unknown furniture_choice %q", in.FurnitureChoice)
	}
}
