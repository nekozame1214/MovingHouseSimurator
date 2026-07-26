package calc

import (
	"testing"

	"github.com/nekozame1214/MovingHouseSimurator/backend/internal/pricingconfig"
)

func TestInfrastructureCost_Transfer(t *testing.T) {
	in := baseInput()
	in.InternetLine = InternetLineTransfer

	result, err := InfrastructureCost(in)
	if err != nil {
		t.Fatalf("InfrastructureCost() error: %v", err)
	}

	want := pricingconfig.YenRange{
		Min: pricingconfig.LineTransferCostRange.Min + pricingconfig.UtilitiesSwitchCostRange.Min,
		Max: pricingconfig.LineTransferCostRange.Max + pricingconfig.UtilitiesSwitchCostRange.Max,
	}
	if got := result.Range(); got != want {
		t.Errorf("Range() = %+v, want %+v", got, want)
	}
}

func TestInfrastructureCost_NewInstallIsMoreExpensiveThanTransfer(t *testing.T) {
	transfer := baseInput()
	transfer.InternetLine = InternetLineTransfer
	newInstall := baseInput()
	newInstall.InternetLine = InternetLineNewInstall

	transferResult, err := InfrastructureCost(transfer)
	if err != nil {
		t.Fatalf("InfrastructureCost() error: %v", err)
	}
	newInstallResult, err := InfrastructureCost(newInstall)
	if err != nil {
		t.Fatalf("InfrastructureCost() error: %v", err)
	}

	if newInstallResult.Range().Min <= transferResult.Range().Min {
		t.Errorf("new_install range %+v should be higher than transfer range %+v", newInstallResult.Range(), transferResult.Range())
	}
}

func TestInfrastructureCost_RejectsUnknownOption(t *testing.T) {
	in := baseInput()
	in.InternetLine = InternetLineOption("invalid")

	if _, err := InfrastructureCost(in); err == nil {
		t.Error("InfrastructureCost() with an unknown internet_line option should return an error")
	}
}
