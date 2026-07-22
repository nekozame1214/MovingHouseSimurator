package pricingconfig

// FurniturePurchaseRange は世帯タイプごとの家具・家電新規購入費用レンジを
// 予算感(BudgetLevel)別に持つ。「持参する」場合はこのテーブルを使わず0円
// （ただしhousehold_moving.goのチェックリストで分解組立費用が発生する）。
type FurniturePurchaseRange struct {
	Economy  YenRange
	Standard YenRange
	Premium  YenRange
}

// ForLevel は予算感に対応するレンジを返す。okがfalseの場合は未知の
// BudgetLevelが渡されたことを示す。
func (r FurniturePurchaseRange) ForLevel(level BudgetLevel) (YenRange, bool) {
	switch level {
	case BudgetEconomy:
		return r.Economy, true
	case BudgetStandard:
		return r.Standard, true
	case BudgetPremium:
		return r.Premium, true
	default:
		return YenRange{}, false
	}
}

var FurniturePurchaseCostTable = map[HouseholdType]FurniturePurchaseRange{
	HouseholdSingleCompact: {
		Economy:  YenRange{Min: 150000, Max: 193000},
		Standard: YenRange{Min: 193000, Max: 237000},
		Premium:  YenRange{Min: 237000, Max: 280000},
	},
	HouseholdSingleStandard: {
		Economy:  YenRange{Min: 180000, Max: 227000},
		Standard: YenRange{Min: 227000, Max: 273000},
		Premium:  YenRange{Min: 273000, Max: 320000},
	},
	HouseholdFamily2: {
		Economy:  YenRange{Min: 200000, Max: 260000},
		Standard: YenRange{Min: 260000, Max: 330000},
		Premium:  YenRange{Min: 330000, Max: 400000},
	},
	HouseholdFamily3: {
		Economy:  YenRange{Min: 300000, Max: 383000},
		Standard: YenRange{Min: 383000, Max: 467000},
		Premium:  YenRange{Min: 467000, Max: 550000},
	},
	HouseholdFamily4Plus: {
		Economy:  YenRange{Min: 400000, Max: 500000},
		Standard: YenRange{Min: 500000, Max: 600000},
		Premium:  YenRange{Min: 600000, Max: 700000},
	},
}
