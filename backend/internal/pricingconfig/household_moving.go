package pricingconfig

// HouseholdMovingBase は世帯タイプごとの基本料金・荷物加算無料枠。
type HouseholdMovingBase struct {
	BaseFee       Yen // 基本料金（同一市区町村内・通常期目安）
	FreeAllowance int // 荷物加算の無料枠(pt)
}

var HouseholdMovingBaseTable = map[HouseholdType]HouseholdMovingBase{
	HouseholdSingleCompact:  {BaseFee: 38000, FreeAllowance: 0},
	HouseholdSingleStandard: {BaseFee: 48000, FreeAllowance: 8},
	HouseholdFamily2:        {BaseFee: 78000, FreeAllowance: 15},
	HouseholdFamily3:        {BaseFee: 92000, FreeAllowance: 22},
	HouseholdFamily4Plus:    {BaseFee: 108000, FreeAllowance: 28},
}

// LoadWeightUnitPrice は無料枠を超えた荷物量加算ポイント1ptあたりの単価。
const LoadWeightUnitPrice Yen = 900

// HeavyLoadWarningPointThreshold を超える加算対象ポイントの場合、
// 「大型・特殊な引越し」の注意書きを表示する。
const HeavyLoadWarningPointThreshold = 45

// FurnitureItemKey は大型家具・家電チェックリストの品目キー。
// 家具・家電カテゴリ(furniture.go)の「持参する/新規購入する」分岐と
// カスケードする単一のデータソースであり、二重計上・計上漏れを防ぐため
// このパッケージ内で唯一のテーブルとして扱う。
type FurnitureItemKey string

const (
	ItemBed            FurnitureItemKey = "bed"              // ベッド（ダブル/クイーン以上）
	ItemSofa           FurnitureItemKey = "sofa"             // 二人掛け以上のソファ
	ItemLargeFridge    FurnitureItemKey = "large_fridge"     // 大型冷蔵庫（400L以上）
	ItemDrumWasher     FurnitureItemKey = "drum_washer"      // ドラム式洗濯機
	ItemDiningTable    FurnitureItemKey = "dining_table"     // ダイニングテーブル（4人掛け以上）
	ItemLargeCupboard  FurnitureItemKey = "large_cupboard"   // 大型食器棚・キャビネット
	ItemLargeBookshelf FurnitureItemKey = "large_bookshelf"  // 大型本棚・書棚
	ItemTV             FurnitureItemKey = "tv"               // テレビ（50型以上）
	ItemOtherLarge     FurnitureItemKey = "other_large"      // その他大型家具・家電（1点あたり）
	ItemCardboardBox10 FurnitureItemKey = "cardboard_box_10" // ダンボール10箱ごと
)

// ChecklistItem はチェックリスト品目ごとのポイントと分解組立費用。
// DisassemblyFeeが0でない品目は、「持参する」場合のみ分解組立費用が発生する。
type ChecklistItem struct {
	Points         int
	DisassemblyFee Yen
}

var ChecklistItems = map[FurnitureItemKey]ChecklistItem{
	ItemBed:            {Points: 5, DisassemblyFee: 4000},
	ItemSofa:           {Points: 5},
	ItemLargeFridge:    {Points: 6},
	ItemDrumWasher:     {Points: 5},
	ItemDiningTable:    {Points: 4, DisassemblyFee: 4000},
	ItemLargeCupboard:  {Points: 4, DisassemblyFee: 4000},
	ItemLargeBookshelf: {Points: 4, DisassemblyFee: 4000},
	ItemTV:             {Points: 3},
	ItemOtherLarge:     {Points: 4},
	ItemCardboardBox10: {Points: 2},
}

// OtherLargeItemMaxCount は「その他大型家具・家電」の入力可能な上限点数。
const OtherLargeItemMaxCount = 10

// DistanceBand は距離係数の適用区分。UpperKMはこのバンドが適用される
// 距離の上限(km)で、DistanceBandsは昇順に並んでいる前提。
type DistanceBand struct {
	UpperKM float64
	Rate    Rate
}

// DistanceBands は同一市区町村内(0km)からのバンド区分。500km超は
// DistanceOverLimit系の定数で別途加算する。
var DistanceBands = []DistanceBand{
	{UpperKM: 0, Rate: 1.0},
	{UpperKM: 20, Rate: 1.15},
	{UpperKM: 60, Rate: 1.2},
	{UpperKM: 120, Rate: 1.25},
	{UpperKM: 250, Rate: 1.35},
	{UpperKM: 500, Rate: 1.6},
}

const (
	DistanceOverLimitBaseRate Rate    = 1.6  // 500km超の基準倍率
	DistanceOverLimitStepKM   float64 = 100  // 加算する距離刻み(km)
	DistanceOverLimitStepRate Rate    = 0.08 // 100kmごとの加算率(+8%)
)

// SeasonRates は世帯タイプごとの繁忙期・閑散期・通常期係数。
type SeasonRates struct {
	MarchApril Rate // 3〜4月（繁忙期）
	JuneToSept Rate // 6〜9月（繁忙期非該当時のみ適用）
	Normal     Rate // それ以外（通常期）
}

var BusySeasonRateTable = map[HouseholdType]SeasonRates{
	HouseholdSingleCompact:  {MarchApril: 1.6, JuneToSept: 0.95, Normal: 1.0},
	HouseholdSingleStandard: {MarchApril: 1.6, JuneToSept: 0.95, Normal: 1.0},
	HouseholdFamily2:        {MarchApril: 1.8, JuneToSept: 0.95, Normal: 1.0},
	HouseholdFamily3:        {MarchApril: 2.0, JuneToSept: 0.95, Normal: 1.0},
	HouseholdFamily4Plus:    {MarchApril: 2.0, JuneToSept: 0.95, Normal: 1.0},
}

// 曜日係数。
const (
	WeekdayRate        Rate = 1.0 // 平日・こだわらない
	WeekendHolidayRate Rate = 1.1 // 土日祝こだわり
)

// オプション料金（定額加算）。
const (
	OptionPackingFee          Yen = 15000 // 梱包代行
	OptionACRemoveInstallFee  Yen = 12000 // エアコン脱着（1台あたり）
	OptionJunkRemovalFee      Yen = 10000 // 不用品回収
	OptionLargeSpecialItemFee Yen = 20000 // 大型特殊品対応（ピアノ・金庫等）
)

// BuildingNoElevatorSurcharge は3階以上でエレベーターなしの場合の加算額
// （出発地・到着地それぞれに適用）。
const BuildingNoElevatorSurcharge Yen = 5000

// EstimateModeBounds は簡易/詳細モードごとの下限・上限倍率。
type EstimateModeBounds struct {
	MinMultiplier Rate
	MaxMultiplier Rate
}

var EstimateModeBoundsTable = map[EstimateMode]EstimateModeBounds{
	ModeSimple:   {MinMultiplier: 0.80, MaxMultiplier: 1.35},
	ModeDetailed: {MinMultiplier: 0.85, MaxMultiplier: 1.25},
}
