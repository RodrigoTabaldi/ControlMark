package gpu

import (
	"math"
	"testing"
	"time"
)

func TestTemperatureObservationValidation(t *testing.T) {
	now := time.Now()
	v := 40.0
	valid := Device{UUID: "GPU-test", Temperature: &v}
	o, e := temperatureObservation(valid, now, now.Add(time.Millisecond))
	if e != nil || o.Celsius != 40 || o.UUID != "GPU-test" {
		t.Fatal(o, e)
	}
	invalid := []Device{{UUID: "GPU-test"}, {Temperature: &v}, {UUID: "GPU-test", Temperature: func() *float64 { x := math.NaN(); return &x }()}}
	for _, d := range invalid {
		if _, e = temperatureObservation(d, now, now); e == nil {
			t.Fatal("invalid sample accepted")
		}
	}
	if _, e = temperatureObservation(valid, now, now.Add(-time.Second)); e == nil {
		t.Fatal("invalid query interval accepted")
	}
}
