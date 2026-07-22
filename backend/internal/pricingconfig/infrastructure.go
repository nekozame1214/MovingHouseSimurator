package pricingconfig

// インターネット回線・電気ガス水道の切替費用レンジ。
var (
	LineTransferCostRange    = YenRange{Min: 5000, Max: 22000}  // 回線移転（引き継ぎ）
	LineNewInstallCostRange  = YenRange{Min: 15000, Max: 30000} // 回線新規契約
	UtilitiesSwitchCostRange = YenRange{Min: 0, Max: 5000}      // 電気・ガス・水道
)
