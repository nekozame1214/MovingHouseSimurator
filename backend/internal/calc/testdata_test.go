package calc

import "github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"

// baseInput は各テストが必要な項目だけ上書きして使う、
// 全分岐が「安く確定する」共通のベースケース。
func baseInput() Input {
	return Input{
		HouseholdType:   pricingconfig.HouseholdFamily2,
		DistanceKM:      10,
		MoveMonth:       10, // 通常期
		WeekdayPref:     WeekdayPrefWeekday,
		NewRent:         80000,
		KeyMoney:        pricingconfig.KeyMoneyNone,
		Guarantor:       pricingconfig.GuarantorNotUsed,
		FurnitureChoice: FurnitureChoiceBring,
		Penalty:         pricingconfig.PenaltyNone,
		HasPet:          false,
		IsSmoker:        false,
		InternetLine:    InternetLineTransfer,
	}
}
