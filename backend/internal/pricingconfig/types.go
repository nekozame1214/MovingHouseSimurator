package pricingconfig

// Yen は円単位の金額（整数、銭は扱わない）。
type Yen int

// Rate は基準額に掛ける倍率（距離係数・繁忙期係数など）。
type Rate float64

// YenRange は下限・上限を持つ金額レンジ。自然変動を表す。
type YenRange struct {
	Min Yen
	Max Yen
}

// RateRange は下限・上限を持つ倍率レンジ。自然変動を表す。
type RateRange struct {
	Min Rate
	Max Rate
}

// FixedYen は分岐で確定した単一の金額を、レンジ幅ゼロのYenRangeとして表す。
func FixedYen(v Yen) YenRange { return YenRange{Min: v, Max: v} }

// FixedRate は分岐で確定した単一の倍率を、レンジ幅ゼロのRateRangeとして表す。
func FixedRate(v Rate) RateRange { return RateRange{Min: v, Max: v} }

// HouseholdType は世帯タイプ。荷物量・基本料金・原状回復費用等、
// 複数のテーブルで共通のキーとして使う。
type HouseholdType string

const (
	HouseholdSingleCompact  HouseholdType = "single_1r_1k"    // 単身（1R・1K目安）
	HouseholdSingleStandard HouseholdType = "single_1dk_1ldk" // 単身（1DK・1LDK目安）
	HouseholdFamily2        HouseholdType = "family_2"        // 2人家族
	HouseholdFamily3        HouseholdType = "family_3"        // 3人家族
	HouseholdFamily4Plus    HouseholdType = "family_4_plus"   // 4人以上家族
)

// AllHouseholdTypes はテーブル網羅性テストやUI列挙で使う安定した順序。
var AllHouseholdTypes = []HouseholdType{
	HouseholdSingleCompact,
	HouseholdSingleStandard,
	HouseholdFamily2,
	HouseholdFamily3,
	HouseholdFamily4Plus,
}

// BudgetLevel は家具・家電を新規購入する場合の予算感。
type BudgetLevel string

const (
	BudgetEconomy  BudgetLevel = "economy"  // 予算重視
	BudgetStandard BudgetLevel = "standard" // 標準
	BudgetPremium  BudgetLevel = "premium"  // こだわる
)

// AllBudgetLevels はテーブル網羅性テストやUI列挙で使う安定した順序。
var AllBudgetLevels = []BudgetLevel{BudgetEconomy, BudgetStandard, BudgetPremium}

// KeyMoneyOption は礼金の分岐。
type KeyMoneyOption string

const (
	KeyMoneyNone    KeyMoneyOption = "none"    // なし
	KeyMoneyPresent KeyMoneyOption = "present" // あり
	KeyMoneyUnknown KeyMoneyOption = "unknown" // わからない
)

// GuarantorOption は保証会社利用の分岐。
type GuarantorOption string

const (
	GuarantorUsed    GuarantorOption = "used"     // 利用する
	GuarantorNotUsed GuarantorOption = "not_used" // 利用しない
	GuarantorUnknown GuarantorOption = "unknown"  // わからない
)

// PenaltyOption は中途解約違約金の特約の分岐。
type PenaltyOption string

const (
	PenaltyNone         PenaltyOption = "none"           // 特約なし
	PenaltyOneMonth     PenaltyOption = "one_month"      // 1ヶ月分
	PenaltyOneHalfMonth PenaltyOption = "one_half_month" // 1.5ヶ月分
	PenaltyTwoMonths    PenaltyOption = "two_months"     // 2ヶ月分
	PenaltyUnknown      PenaltyOption = "unknown"        // わからない
)

// EstimateMode は引越し業者費用の簡易/詳細モード。
type EstimateMode string

const (
	ModeSimple   EstimateMode = "simple"   // ステップ2未入力
	ModeDetailed EstimateMode = "detailed" // ステップ2に1項目以上入力
)
