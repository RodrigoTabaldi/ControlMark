package control

import (
	"math"
	"testing"
)

func TestGPUPowerReductionPolicy(t *testing.T) {
	valid := GPUPowerBounds{"GPU-test", 45, 75, 70}
	cases := []struct {
		name      string
		b         GPUPowerBounds
		requested float64
		allowed   bool
	}{{"reduction", valid, 55, true}, {"minimum", valid, 45, true}, {"unchanged", valid, 70, true}, {"increase", valid, 71, false}, {"below", valid, 44, false}, {"above", valid, 76, false}, {"not finite", valid, math.NaN(), false}, {"missing id", GPUPowerBounds{"", 45, 75, 70}, 55, false}, {"inverted bounds", GPUPowerBounds{"GPU-test", 80, 75, 70}, 60, false}, {"current outside", GPUPowerBounds{"GPU-test", 45, 75, 80}, 60, false}, {"infinite bound", GPUPowerBounds{"GPU-test", 45, math.Inf(1), 70}, 60, false}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := ValidateGPUPowerReduction(tc.b, tc.requested)
			if (e == nil) != tc.allowed {
				t.Fatalf("unexpected result: %v", e)
			}
		})
	}
}
