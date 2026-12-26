package control

import (
	"fmt"
	"math"
)

// GPUPowerBounds describes a snapshot from a vendor driver. A valid snapshot
// does not prove write permissions or authorize a hardware change.
type GPUPowerBounds struct {
	DeviceID     string
	MinimumWatts float64
	MaximumWatts float64
	CurrentWatts float64
}

// ValidateGPUPowerReduction is deliberately limited to non-increasing changes.
// A production caller must separately establish device identity, acquire the
// authorized service and persist recovery data before making a driver call.
func ValidateGPUPowerReduction(b GPUPowerBounds, requested float64) error {
	finite := func(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
	if b.DeviceID == "" || !finite(b.MinimumWatts) || !finite(b.MaximumWatts) || !finite(b.CurrentWatts) || !finite(requested) {
		return fmt.Errorf("identidade ou limite inválido")
	}
	if b.MinimumWatts <= 0 || b.MaximumWatts < b.MinimumWatts || b.CurrentWatts < b.MinimumWatts || b.CurrentWatts > b.MaximumWatts {
		return fmt.Errorf("faixa do driver inconsistente")
	}
	if requested < b.MinimumWatts || requested > b.MaximumWatts {
		return fmt.Errorf("limite fora da faixa do fabricante")
	}
	if requested > b.CurrentWatts {
		return fmt.Errorf("aumento de potência não é permitido")
	}
	return nil
}
