package calc

import (
	"testing"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

func TestNewResidenceCost(t *testing.T) {
	in := baseInput()
	in.NewRent = 80000
	in.KeyMoney = pricingconfig.KeyMoneyNone
	in.Guarantor = pricingconfig.GuarantorNotUsed

	result, err := NewResidenceCost(in)
	if err != nil {
		t.Fatalf("NewResidenceCost() error: %v", err)
	}

	// 敷金80000 + 前家賃80000 = 160000円が固定額として乗る（礼金・保証会社は0円固定）。
	if result.Fixed < 160000 {
		t.Errorf("Fixed = %d, want >= 160000 (deposit + advance rent)", result.Fixed)
	}

	// 仲介手数料・火災保険・鍵交換代は自然変動としてレンジが残る。
	if result.Variable.Min >= result.Variable.Max {
		t.Errorf("Variable = %+v, want a genuine range (Min < Max)", result.Variable)
	}
}

func TestNewResidenceCost_KeyMoneyPresentIsVariable(t *testing.T) {
	in := baseInput()
	in.KeyMoney = pricingconfig.KeyMoneyPresent

	result, err := NewResidenceCost(in)
	if err != nil {
		t.Fatalf("NewResidenceCost() error: %v", err)
	}

	if result.Range().Min <= 0 {
		t.Errorf("Range().Min = %d, want > 0 when key_money is present", result.Range().Min)
	}
}

func TestNewResidenceCost_RejectsNonPositiveRent(t *testing.T) {
	in := baseInput()
	in.NewRent = 0

	if _, err := NewResidenceCost(in); err == nil {
		t.Error("NewResidenceCost() with NewRent=0 should return an error")
	}
}

func TestNewResidenceCost_RejectsUnknownOption(t *testing.T) {
	in := baseInput()
	in.KeyMoney = pricingconfig.KeyMoneyOption("invalid")

	if _, err := NewResidenceCost(in); err == nil {
		t.Error("NewResidenceCost() with an unknown key_money option should return an error")
	}
}
