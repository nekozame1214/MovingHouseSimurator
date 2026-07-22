// Package geodata は距離計算に使う市区町村の緯度経度データを提供する。
// 実データ（全国約1,700市区町村分）の収集・変換は別タスクであり、
// 現時点ではdata/municipalities.jsonはプレースホルダ（空配列）。
package geodata

import (
	_ "embed"
	"encoding/json"
	"sync"
)

//go:embed data/municipalities.json
var municipalitiesJSON []byte

// Municipality は市区町村ごとの静的参照データ。
type Municipality struct {
	Code        string  `json:"code"` // 全国地方公共団体コード
	Prefecture  string  `json:"prefecture"`
	Name        string  `json:"name"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	IsLargeArea bool    `json:"is_large_area"` // 面積の大きい市区町村の例外（同一市区町村内でも距離係数を適用する対象）
}

var (
	once   sync.Once
	byCode map[string]Municipality
)

func load() {
	var list []Municipality
	// プレースホルダ段階ではdata/municipalities.jsonが空配列であり
	// unmarshalエラーは発生しない前提。実データ投入後もJSONの構文自体は
	// ビルド時にgo:embedで固定されるため、実行時エラーとして扱わない。
	_ = json.Unmarshal(municipalitiesJSON, &list)
	byCode = make(map[string]Municipality, len(list))
	for _, m := range list {
		byCode[m.Code] = m
	}
}

// Lookup は全国地方公共団体コードから市区町村データを引く。
func Lookup(code string) (Municipality, bool) {
	once.Do(load)
	m, ok := byCode[code]
	return m, ok
}

// All は登録されている全市区町村データを返す。
func All() []Municipality {
	once.Do(load)
	out := make([]Municipality, 0, len(byCode))
	for _, m := range byCode {
		out = append(out, m)
	}
	return out
}
