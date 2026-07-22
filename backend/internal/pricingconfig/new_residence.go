package pricingconfig

// 敷金・前家賃は家賃に対するほぼ固定の倍率。
const (
	DepositMultiplier     Rate = 1.0 // 敷金 = 家賃 × 1.0
	AdvanceRentMultiplier Rate = 1.0 // 前家賃 = 家賃 × 1.0
)

// KeyMoneyMultiplierRange は礼金の分岐ごとの家賃倍率レンジ。
var KeyMoneyMultiplierRange = map[KeyMoneyOption]RateRange{
	KeyMoneyNone:    FixedRate(0),
	KeyMoneyPresent: {Min: 0.8, Max: 1.5},
	KeyMoneyUnknown: {Min: 0, Max: 1.5},
}

// GuarantorMultiplierRange は保証会社利用の分岐ごとの家賃倍率レンジ。
var GuarantorMultiplierRange = map[GuarantorOption]RateRange{
	GuarantorUsed:    FixedRate(0.7),
	GuarantorNotUsed: FixedRate(0),
	GuarantorUnknown: {Min: 0, Max: 1.0},
}

// BrokerageFeeMultiplierRange は仲介手数料の家賃倍率レンジ（自然変動）。
var BrokerageFeeMultiplierRange = RateRange{Min: 0.55, Max: 1.1}

// FireInsuranceCostRange は火災保険料のレンジ（自然変動）。
var FireInsuranceCostRange = YenRange{Min: 15000, Max: 25000}

// KeyReplacementCostRange は鍵交換代のレンジ（自然変動）。
var KeyReplacementCostRange = YenRange{Min: 10000, Max: 20000}
