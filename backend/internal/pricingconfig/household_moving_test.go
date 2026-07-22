package pricingconfig

import "testing"

// TestHouseholdTypeTablesAreExhaustive は、世帯タイプをキーに持つ主要テーブルが
// AllHouseholdTypesの全要素をカバーしていることを確認する。将来世帯タイプが
// 増減した際にテーブル更新漏れを検知するためのテスト。
func TestHouseholdTypeTablesAreExhaustive(t *testing.T) {
	tables := map[string]int{
		"HouseholdMovingBaseTable":   len(HouseholdMovingBaseTable),
		"BusySeasonRateTable":        len(BusySeasonRateTable),
		"RestorationCostTable":       len(RestorationCostTable),
		"FurniturePurchaseCostTable": len(FurniturePurchaseCostTable),
	}

	for name, size := range tables {
		if size != len(AllHouseholdTypes) {
			t.Errorf("%s has %d entries, want %d (one per AllHouseholdTypes)", name, size, len(AllHouseholdTypes))
		}
	}

	for _, ht := range AllHouseholdTypes {
		if _, ok := HouseholdMovingBaseTable[ht]; !ok {
			t.Errorf("HouseholdMovingBaseTable missing entry for %q", ht)
		}
		if _, ok := BusySeasonRateTable[ht]; !ok {
			t.Errorf("BusySeasonRateTable missing entry for %q", ht)
		}
		if _, ok := RestorationCostTable[ht]; !ok {
			t.Errorf("RestorationCostTable missing entry for %q", ht)
		}
		if _, ok := FurniturePurchaseCostTable[ht]; !ok {
			t.Errorf("FurniturePurchaseCostTable missing entry for %q", ht)
		}
	}
}

// TestDistanceBandsAreSortedAscending はDistanceRateFor等のバンド探索が
// 前提とする「UpperKM昇順」が崩れていないことを保証する。
func TestDistanceBandsAreSortedAscending(t *testing.T) {
	for i := 1; i < len(DistanceBands); i++ {
		if DistanceBands[i].UpperKM <= DistanceBands[i-1].UpperKM {
			t.Fatalf("DistanceBands not strictly ascending at index %d: %v <= %v", i, DistanceBands[i].UpperKM, DistanceBands[i-1].UpperKM)
		}
	}
}

// TestFurniturePurchaseRangeForLevel は3つの予算感すべてが解決でき、
// 未知のBudgetLevelはokがfalseになることを確認する。
func TestFurniturePurchaseRangeForLevel(t *testing.T) {
	r := FurniturePurchaseCostTable[HouseholdFamily2]

	for _, level := range AllBudgetLevels {
		if _, ok := r.ForLevel(level); !ok {
			t.Errorf("ForLevel(%q) returned ok=false, want true", level)
		}
	}

	if _, ok := r.ForLevel(BudgetLevel("unknown_level")); ok {
		t.Error("ForLevel with unknown BudgetLevel returned ok=true, want false")
	}
}
