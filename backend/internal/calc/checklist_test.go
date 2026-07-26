package calc

import (
	"testing"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

func TestResolveChecklist_Bring(t *testing.T) {
	checklist := map[pricingconfig.FurnitureItemKey]int{
		pricingconfig.ItemBed:         1, // +5pt, 分解4000円
		pricingconfig.ItemDiningTable: 1, // +4pt, 分解4000円
		pricingconfig.ItemSofa:        1, // +5pt, 分解なし
	}

	res := ResolveChecklist(checklist, FurnitureChoiceBring)

	if want := 14; res.TotalPoints != want {
		t.Errorf("TotalPoints = %d, want %d", res.TotalPoints, want)
	}
	if want := pricingconfig.Yen(8000); res.DisassemblyFee != want {
		t.Errorf("DisassemblyFee = %d, want %d", res.DisassemblyFee, want)
	}
}

func TestResolveChecklist_PurchaseNewIgnoresChecklist(t *testing.T) {
	checklist := map[pricingconfig.FurnitureItemKey]int{
		pricingconfig.ItemBed:         1,
		pricingconfig.ItemDiningTable: 1,
	}

	res := ResolveChecklist(checklist, FurnitureChoicePurchaseNew)

	if res.TotalPoints != 0 || res.DisassemblyFee != 0 {
		t.Errorf("ResolveChecklist(purchase_new) = %+v, want zero value", res)
	}
}

// TestFurnitureCascadeIsExclusive は、同一Inputでfurniture_choiceだけを
// 変えた場合に、荷物量加算・分解組立費用・家具家電購入費用が排他的に
// 加算されることを検証する（Issue #3の要求事項）。
func TestFurnitureCascadeIsExclusive(t *testing.T) {
	// 2人家族の無料枠(15pt)を超えるよう十分な点数を積む。
	checklist := map[pricingconfig.FurnitureItemKey]int{
		pricingconfig.ItemBed:         1, // 5pt, 分解4000円
		pricingconfig.ItemDiningTable: 1, // 4pt, 分解4000円
		pricingconfig.ItemSofa:        1, // 5pt
		pricingconfig.ItemLargeFridge: 1, // 6pt
	}
	standard := pricingconfig.BudgetStandard

	bringInput := baseInput()
	bringInput.FurnitureChoice = FurnitureChoiceBring
	bringInput.Checklist = checklist

	purchaseInput := baseInput()
	purchaseInput.FurnitureChoice = FurnitureChoicePurchaseNew
	purchaseInput.Checklist = checklist
	purchaseInput.BudgetLevel = &standard

	bringMoving, err := HouseholdMovingCost(bringInput)
	if err != nil {
		t.Fatalf("HouseholdMovingCost(bring) error: %v", err)
	}
	bringFurniture, err := FurnitureCost(bringInput)
	if err != nil {
		t.Fatalf("FurnitureCost(bring) error: %v", err)
	}
	purchaseMoving, err := HouseholdMovingCost(purchaseInput)
	if err != nil {
		t.Fatalf("HouseholdMovingCost(purchase_new) error: %v", err)
	}
	purchaseFurniture, err := FurnitureCost(purchaseInput)
	if err != nil {
		t.Fatalf("FurnitureCost(purchase_new) error: %v", err)
	}

	// 持参時: 家具家電費用は0円、荷物量ポイント・分解組立費用は非ゼロ。
	if r := bringFurniture.Range(); r.Min != 0 || r.Max != 0 {
		t.Errorf("bring: FurnitureCost().Range() = %+v, want {0,0}", r)
	}
	if bringMoving.LoadPoints == 0 {
		t.Error("bring: LoadPoints = 0, want > 0 (checklist should count toward load)")
	}
	if bringMoving.Fixed < 8000 {
		t.Errorf("bring: HouseholdMoving.Fixed = %d, want >= 8000 (disassembly fee included)", bringMoving.Fixed)
	}

	// 新規購入時: 家具家電費用は非ゼロ、荷物量ポイントは0（チェックリスト除外）、
	// 分解組立費用は加算されない。
	if r := purchaseFurniture.Range(); r.Min <= 0 {
		t.Errorf("purchase_new: FurnitureCost().Range().Min = %d, want > 0", r.Min)
	}
	if purchaseMoving.LoadPoints != 0 {
		t.Errorf("purchase_new: LoadPoints = %d, want 0 (checklist should not count)", purchaseMoving.LoadPoints)
	}

	// 排他性: 両方に同時に費用が乗ることはない。
	if bringFurniture.Range().Max > 0 && purchaseMoving.LoadPoints > 0 {
		t.Error("cascade is not exclusive: both furniture cost and load points are non-zero across cases")
	}
}
