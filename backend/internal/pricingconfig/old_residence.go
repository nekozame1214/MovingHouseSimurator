package pricingconfig

// PenaltyMultiplierRange は中途解約違約金の特約ごとの現住居家賃倍率レンジ。
var PenaltyMultiplierRange = map[PenaltyOption]RateRange{
	PenaltyNone:         FixedRate(0),
	PenaltyOneMonth:     FixedRate(1.0),
	PenaltyOneHalfMonth: FixedRate(1.5),
	PenaltyTwoMonths:    FixedRate(2.0),
	PenaltyUnknown:      {Min: 1.0, Max: 2.0},
}

// RestorationCostBase は世帯タイプごとの原状回復費用の内訳。
// 借主負担額 = FixedFloor + Depreciable × max(0, (RestorationUsefulLifeYears - 居住年数) / RestorationUsefulLifeYears)
// FixedFloorとDepreciableを分離しているのは、居住年数が耐用年数を超えても
// 借主負担が0円にならないようにするため（v6でのレビュー対応）。
type RestorationCostBase struct {
	FixedFloor  YenRange // 固定下限（ハウスクリーニング代等、経年劣化に関わらず発生）
	Depreciable YenRange // 経年劣化調整対象の総額目安
}

var RestorationCostTable = map[HouseholdType]RestorationCostBase{
	HouseholdSingleCompact:  {FixedFloor: YenRange{Min: 8000, Max: 12000}, Depreciable: YenRange{Min: 44000, Max: 96000}},
	HouseholdSingleStandard: {FixedFloor: YenRange{Min: 10000, Max: 15000}, Depreciable: YenRange{Min: 60000, Max: 130000}},
	HouseholdFamily2:        {FixedFloor: YenRange{Min: 30000, Max: 45000}, Depreciable: YenRange{Min: 240000, Max: 410000}},
	HouseholdFamily3:        {FixedFloor: YenRange{Min: 40000, Max: 60000}, Depreciable: YenRange{Min: 320000, Max: 580000}},
	HouseholdFamily4Plus:    {FixedFloor: YenRange{Min: 60000, Max: 90000}, Depreciable: YenRange{Min: 480000, Max: 820000}},
}

// RestorationUsefulLifeYears は原状回復費用の経年劣化調整に使う耐用年数基準
// （壁紙クロスの耐用年数6年を代表値とした簡易モデル）。
const RestorationUsefulLifeYears = 6

// DefaultResidenceYears は居住年数が未入力の場合に仮定する年数。
// 統計的な裏付けのない仮定値（残る検討事項を参照）。
const DefaultResidenceYears = 3

// ペット飼育・喫煙の有無による原状回復費用への加算レンジ。
var (
	PetSurchargeRange     = YenRange{Min: 20000, Max: 100000}
	SmokingSurchargeRange = YenRange{Min: 30000, Max: 80000}
)
