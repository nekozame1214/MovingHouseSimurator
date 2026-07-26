package calc

import (
	"sort"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

// WhatIf はInputのうち月・曜日こだわりだけを差し替えるオーバーライド。
type WhatIf struct {
	Month       *int
	WeekdayPref *WeekdayPreference
}

// Apply はwにセットされたフィールドだけをinに上書きしたコピーを返す。
func (w WhatIf) Apply(in Input) Input {
	out := in
	if w.Month != nil {
		out.MoveMonth = *w.Month
	}
	if w.WeekdayPref != nil {
		out.WeekdayPref = *w.WeekdayPref
	}
	return out
}

// SavingsHint は時期・曜日を変えた場合に安くなる節約シミュレーション結果。
type SavingsHint struct {
	Kind              string            `json:"kind"` // "month" | "weekday"
	WhatIf            WhatIf            `json:"what_if"`
	CurrentCenter     pricingconfig.Yen `json:"current_center"`
	AlternativeCenter pricingconfig.Yen `json:"alternative_center"`
	SavingsAmount     pricingconfig.Yen `json:"savings_amount"` // current - alternative（正の場合のみ）
}

// SimulateSavings は月・曜日をそれぞれ独立に変えた場合の引越し業者費用
// 中心値を再計算し、現在より安くなる候補だけを節約額の大きい順に返す。
// 月は3-4月/6-9月/それ以外の3バケットで係数が同一なため、各バケットの
// 代表月のみを試す（12ヶ月すべて試すと同一バケット内で重複ヒントが出る）。
func SimulateSavings(in Input) ([]SavingsHint, error) {
	current, err := HouseholdMovingCost(in)
	if err != nil {
		return nil, err
	}
	currentCenter := current.Center()

	var hints []SavingsHint
	for _, m := range representativeMonths(in.MoveMonth) {
		month := m
		alt := WhatIf{Month: &month}
		r, err := HouseholdMovingCost(alt.Apply(in))
		if err != nil {
			return nil, err
		}
		if c := r.Center(); c < currentCenter {
			hints = append(hints, SavingsHint{
				Kind: "month", WhatIf: alt,
				CurrentCenter: currentCenter, AlternativeCenter: c, SavingsAmount: currentCenter - c,
			})
		}
	}
	for _, p := range []WeekdayPreference{WeekdayPrefWeekday, WeekdayPrefWeekendHoliday} {
		if p == in.WeekdayPref {
			continue
		}
		pref := p
		alt := WhatIf{WeekdayPref: &pref}
		r, err := HouseholdMovingCost(alt.Apply(in))
		if err != nil {
			return nil, err
		}
		if c := r.Center(); c < currentCenter {
			hints = append(hints, SavingsHint{
				Kind: "weekday", WhatIf: alt,
				CurrentCenter: currentCenter, AlternativeCenter: c, SavingsAmount: currentCenter - c,
			})
		}
	}

	sort.Slice(hints, func(i, j int) bool { return hints[i].SavingsAmount > hints[j].SavingsAmount })
	return hints, nil
}

// representativeMonths は現在の月が属するバケットを除いた各バケットの代表月を返す。
func representativeMonths(currentMonth int) []int {
	buckets := map[string]int{"march_april": 3, "june_sept": 6, "normal": 10}
	var current string
	switch {
	case currentMonth == 3 || currentMonth == 4:
		current = "march_april"
	case currentMonth >= 6 && currentMonth <= 9:
		current = "june_sept"
	default:
		current = "normal"
	}
	var out []int
	for name, m := range buckets {
		if name != current {
			out = append(out, m)
		}
	}
	sort.Ints(out)
	return out
}
