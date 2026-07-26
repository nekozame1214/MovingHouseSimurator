package calc

import (
	"math"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

// Category はResult内の5カテゴリを識別するキー。
type Category string

const (
	CategoryNewResidence    Category = "new_residence"
	CategoryOldResidence    Category = "old_residence"
	CategoryHouseholdMoving Category = "household_moving"
	CategoryFurniture       Category = "furniture"
	CategoryInfrastructure  Category = "infrastructure"
)

// WeekdayPreference は曜日こだわりの分岐。
type WeekdayPreference string

const (
	WeekdayPrefWeekday        WeekdayPreference = "weekday"
	WeekdayPrefWeekendHoliday WeekdayPreference = "weekend_holiday"
	WeekdayPrefNoPreference   WeekdayPreference = "no_preference" // weekdayと同じ倍率
)

// FurnitureChoice は家具・家電の持参/新規購入の分岐。
type FurnitureChoice string

const (
	FurnitureChoiceBring       FurnitureChoice = "bring"
	FurnitureChoicePurchaseNew FurnitureChoice = "purchase_new"
)

// InternetLineOption はインターネット回線の分岐。
type InternetLineOption string

const (
	InternetLineTransfer   InternetLineOption = "transfer"
	InternetLineNewInstall InternetLineOption = "new_install"
)

// BuildingCondition は出発地・到着地それぞれの建物条件（ステップ2、任意）。
type BuildingCondition struct {
	Floor       int  `json:"floor"`
	HasElevator bool `json:"has_elevator"`
}

// Surcharge は3階以上かつエレベーターなしの場合の加算額。nilレシーバ
// （未入力）は0円（加算なし）を返す。
func (b *BuildingCondition) Surcharge() pricingconfig.Yen {
	if b == nil || b.Floor < 3 || b.HasElevator {
		return 0
	}
	return pricingconfig.BuildingNoElevatorSurcharge
}

// MovingOptions は引越し業者費用のオプション（ステップ2、任意、複数選択）。
type MovingOptions struct {
	Packing              bool `json:"packing,omitempty"`
	ACRemoveInstallCount int  `json:"ac_remove_install_count,omitempty"` // 台数
	JunkRemoval          bool `json:"junk_removal,omitempty"`
	LargeSpecialItem     bool `json:"large_special_item,omitempty"`
}

// Total はオプション定額の合計。
func (o MovingOptions) Total() pricingconfig.Yen {
	total := pricingconfig.Yen(o.ACRemoveInstallCount) * pricingconfig.OptionACRemoveInstallFee
	if o.Packing {
		total += pricingconfig.OptionPackingFee
	}
	if o.JunkRemoval {
		total += pricingconfig.OptionJunkRemovalFee
	}
	if o.LargeSpecialItem {
		total += pricingconfig.OptionLargeSpecialItemFee
	}
	return total
}

// Input はフォーム入力全体（ステップ1必須 + ステップ2任意）。値型として
// 扱う前提（savings.goのwhat-if再計算で `in2 := in` による複製に依存する）。
type Input struct {
	// --- ステップ1（必須） ---
	HouseholdType   pricingconfig.HouseholdType   `json:"household_type"`
	DistanceKM      float64                       `json:"distance_km"` // 呼び出し側で解決済み(都道府県/市区町村→km変換はスコープ外)
	MoveMonth       int                           `json:"move_month"`  // 1-12
	WeekdayPref     WeekdayPreference             `json:"weekday_pref"`
	NewRent         pricingconfig.Yen             `json:"new_rent"`
	KeyMoney        pricingconfig.KeyMoneyOption  `json:"key_money"`
	Guarantor       pricingconfig.GuarantorOption `json:"guarantor"`
	FurnitureChoice FurnitureChoice               `json:"furniture_choice"`
	BudgetLevel     *pricingconfig.BudgetLevel    `json:"budget_level,omitempty"` // purchase_new時のみ必須
	Penalty         pricingconfig.PenaltyOption   `json:"penalty"`
	OldRent         pricingconfig.Yen             `json:"old_rent,omitempty"`        // penalty!=none時のみ必須
	ResidenceYears  *int                          `json:"residence_years,omitempty"` // 未入力ならDefaultResidenceYears
	HasPet          bool                          `json:"has_pet"`
	IsSmoker        bool                          `json:"is_smoker"`
	InternetLine    InternetLineOption            `json:"internet_line"`

	// --- ステップ2（任意。1つでも入力されていればdetailedモード） ---
	Checklist                map[pricingconfig.FurnitureItemKey]int `json:"checklist,omitempty"`
	BuildingOrigin           *BuildingCondition                     `json:"building_origin,omitempty"`
	BuildingDest             *BuildingCondition                     `json:"building_dest,omitempty"`
	Options                  MovingOptions                          `json:"options,omitempty"`
	DetailedDistanceProvided bool                                   `json:"detailed_distance_provided,omitempty"` // 市区町村単位でDistanceKMを解決した場合true
}

// EstimateMode はステップ2相当の項目が1つでも入力されていればdetailed、
// なければsimpleをInput自体から機械的に導出する（呼び出し側の指定漏れ・
// 矛盾を構造的に防ぐ）。DetailedDistanceProvided は、距離解決がcalcの
// スコープ外で行われるため、「市区町村を入力したか」をInputに明示的に
// 伝えるためのフラグ。
func (in Input) EstimateMode() pricingconfig.EstimateMode {
	if in.DetailedDistanceProvided ||
		len(in.Checklist) > 0 ||
		in.BuildingOrigin != nil ||
		in.BuildingDest != nil ||
		in.Options != (MovingOptions{}) {
		return pricingconfig.ModeDetailed
	}
	return pricingconfig.ModeSimple
}

// CategoryResult は1カテゴリの試算結果。「分岐で確定した金額」(Fixed)と
// 「自然変動レンジ」(Variable)を分離して保持する（出力仕様v6: 内訳表示で
// この2つを区別する要件に対応するため、単一YenRangeへの統合はしない）。
type CategoryResult struct {
	Category Category               `json:"category"`
	Fixed    pricingconfig.Yen      `json:"fixed"`
	Variable pricingconfig.YenRange `json:"variable"`
}

// Range はFixed+Variableを合算したレンジ。
func (r CategoryResult) Range() pricingconfig.YenRange {
	return pricingconfig.YenRange{Min: r.Fixed + r.Variable.Min, Max: r.Fixed + r.Variable.Max}
}

// Center はFixed+Variableの中央値を合算した中心値。
func (r CategoryResult) Center() pricingconfig.Yen {
	return r.Fixed + centerOfRange(r.Variable)
}

// splitYenRange はMin==Maxなら「分岐で確定した金額」、Min!=Maxなら
// 「自然変動レンジ」として機械的に振り分ける唯一の判定ロジック。
func splitYenRange(yr pricingconfig.YenRange) (pricingconfig.Yen, pricingconfig.YenRange) {
	if yr.Min == yr.Max {
		return yr.Min, pricingconfig.YenRange{}
	}
	return 0, yr
}

func (r *CategoryResult) addYenRange(yr pricingconfig.YenRange) {
	fixed, variable := splitYenRange(yr)
	r.Fixed += fixed
	r.Variable.Min += variable.Min
	r.Variable.Max += variable.Max
}

func (r *CategoryResult) addFixed(y pricingconfig.Yen) { r.Fixed += y }

// addRateOfBase はbase×rr(下限/上限)を計算し丸めた上でaddYenRangeに委譲する。
func (r *CategoryResult) addRateOfBase(base pricingconfig.Yen, rr pricingconfig.RateRange) {
	r.addYenRange(pricingconfig.YenRange{
		Min: roundYen(float64(base) * float64(rr.Min)),
		Max: roundYen(float64(base) * float64(rr.Max)),
	})
}

func roundYen(f float64) pricingconfig.Yen { return pricingconfig.Yen(math.Round(f)) }

func centerOfRange(yr pricingconfig.YenRange) pricingconfig.Yen {
	return roundYen(float64(yr.Min+yr.Max) / 2)
}

// Result は5カテゴリの試算結果と、中心値・レンジの集約値。
type Result struct {
	NewResidence    CategoryResult `json:"new_residence"`
	OldResidence    CategoryResult `json:"old_residence"`
	HouseholdMoving CategoryResult `json:"household_moving"`
	Furniture       CategoryResult `json:"furniture"`
	Infrastructure  CategoryResult `json:"infrastructure"`

	Center pricingconfig.Yen      `json:"center"`
	Range  pricingconfig.YenRange `json:"range"`

	EstimateMode     pricingconfig.EstimateMode `json:"estimate_mode"`
	LoadPoints       int                        `json:"load_points"`
	HeavyLoadWarning bool                       `json:"heavy_load_warning"`
}
