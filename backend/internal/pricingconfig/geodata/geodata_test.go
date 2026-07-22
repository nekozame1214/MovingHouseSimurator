package geodata

import "testing"

// TestLookupAndAllHandleEmptyPlaceholder は、実データ投入前の空プレースホルダ
// (data/municipalities.json = "[]") でもLookup/Allがpanicせず、
// 妥当なゼロ値/空スライスを返すことを確認する。
func TestLookupAndAllHandleEmptyPlaceholder(t *testing.T) {
	if _, ok := Lookup("13101"); ok {
		t.Error("Lookup on empty dataset returned ok=true, want false")
	}

	all := All()
	if all == nil {
		t.Error("All() returned nil, want a non-nil (possibly empty) slice")
	}
}
