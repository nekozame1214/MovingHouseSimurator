package calc

import "github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"

// ChecklistResolution はチェックリスト生入力とFurnitureChoice分岐を解決した
// 結果。household_moving.go・furniture.goはこの構造体（またはFurnitureChoice
// 単体）だけを見て計算すればよく、二重計上・計上漏れの判断ロジックは
// ResolveChecklist一箇所に閉じ込める。
type ChecklistResolution struct {
	TotalPoints    int               // 荷物量加算ポイントの合計（無料枠適用前）
	DisassemblyFee pricingconfig.Yen // 分解組立費用（持参時のみ非ゼロ）
}

// ResolveChecklist はchoiceがBring以外の場合、checklistの中身に関わらず
// ゼロ値を返す（「新規購入する」を選んだ時点でチェックリストの効果は
// 引越し業者費用側に一切波及しない）。
func ResolveChecklist(checklist map[pricingconfig.FurnitureItemKey]int, choice FurnitureChoice) ChecklistResolution {
	if choice != FurnitureChoiceBring {
		return ChecklistResolution{}
	}
	var res ChecklistResolution
	for key, count := range checklist {
		if count <= 0 {
			continue
		}
		item, ok := pricingconfig.ChecklistItems[key]
		if !ok {
			continue
		}
		res.TotalPoints += item.Points * count
		res.DisassemblyFee += item.DisassemblyFee * pricingconfig.Yen(count)
	}
	return res
}
