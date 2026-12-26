package gpu

import (
	"context"
	"fmt"
	"math"
	"time"
)

// TemperatureObservation records the query interval, not the sensor's sampling time.
type TemperatureObservation struct {
	UUID             string
	Celsius          float64
	QueryStartedAt   time.Time
	QueryCompletedAt time.Time
}

func temperatureObservation(d Device, start, end time.Time) (TemperatureObservation, error) {
	if d.UUID == "" || d.Temperature == nil || math.IsNaN(*d.Temperature) || math.IsInf(*d.Temperature, 0) || *d.Temperature < 0 || *d.Temperature > 150 || start.IsZero() || end.Before(start) {
		return TemperatureObservation{}, fmt.Errorf("observação térmica inválida")
	}
	return TemperatureObservation{d.UUID, *d.Temperature, start, end}, nil
}

// ObserveUniqueTemperature fails closed for ambiguous adapters or missing readings.
// It cannot establish the age of a temperature internally cached by the driver.
func ObserveUniqueTemperature(ctx context.Context) (TemperatureObservation, error) {
	start := time.Now()
	d, err := UniqueNvidia(ctx)
	end := time.Now()
	if err != nil {
		return TemperatureObservation{}, err
	}
	if err := ctx.Err(); err != nil {
		return TemperatureObservation{}, err
	}
	return temperatureObservation(d, start, end)
}
