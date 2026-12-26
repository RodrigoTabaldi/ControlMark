// Package thermal validates temperature samples for future guarded workloads.
// It does not itself discover sensors or start workloads.
package thermal

import (
	"fmt"
	"math"
	"time"
)

type Reading struct {
	SensorID   string
	Celsius    float64
	CapturedAt time.Time
}
type Guard struct {
	required map[string]float64
	maxAge   time.Duration
}

// NewGuard requires explicit sensor identifiers and per-sensor stop limits.
func NewGuard(limits map[string]float64, maxAge time.Duration) (*Guard, error) {
	if len(limits) == 0 || maxAge <= 0 || maxAge > 5*time.Second {
		return nil, fmt.Errorf("sensores ou intervalo inválidos")
	}
	copyLimits := make(map[string]float64, len(limits))
	for id, limit := range limits {
		if id == "" || math.IsNaN(limit) || math.IsInf(limit, 0) || limit < 30 || limit > 100 {
			return nil, fmt.Errorf("limite térmico inválido")
		}
		copyLimits[id] = limit
	}
	return &Guard{required: copyLimits, maxAge: maxAge}, nil
}

// Check fails closed if any required sensor is missing, duplicated, invalid, stale,
// from the future, or at/above its configured stop limit.
func (g *Guard) Check(now time.Time, readings []Reading) error {
	seen := make(map[string]bool, len(g.required))
	for _, r := range readings {
		limit, required := g.required[r.SensorID]
		if !required {
			continue
		}
		if seen[r.SensorID] {
			return fmt.Errorf("sensor duplicado: %s", r.SensorID)
		}
		seen[r.SensorID] = true
		if math.IsNaN(r.Celsius) || math.IsInf(r.Celsius, 0) || r.Celsius < -40 || r.Celsius > 150 {
			return fmt.Errorf("sensor inválido: %s", r.SensorID)
		}
		age := now.Sub(r.CapturedAt)
		if r.CapturedAt.IsZero() || age < 0 || age > g.maxAge {
			return fmt.Errorf("sensor desatualizado: %s", r.SensorID)
		}
		if r.Celsius >= limit {
			return fmt.Errorf("limite térmico atingido: %s", r.SensorID)
		}
	}
	for id := range g.required {
		if !seen[id] {
			return fmt.Errorf("sensor ausente: %s", id)
		}
	}
	return nil
}
