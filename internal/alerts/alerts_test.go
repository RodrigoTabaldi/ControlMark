package alerts

import (
	"controlmark/internal/gpu"
	"controlmark/internal/monitoring"
	"controlmark/internal/sensors"
	"math"
	"testing"
	"time"
)

func TestAlertHysteresisAndMissing(t *testing.T) {
	e := New()
	value := 95.0
	for _, i := range []int64{1, 2, 3} {
		e.Observe(monitoring.Snapshot{Timestamp: i, CPUPercent: &value}, time.Unix(i, 0))
	}
	if x := e.Events(); len(x) != 1 || !x[0].Active {
		t.Fatal(x)
	}
	value = 87
	e.Observe(monitoring.Snapshot{Timestamp: 4, CPUPercent: &value}, time.Unix(4, 0))
	if len(e.Events()) != 1 {
		t.Fatal("hysteresis failed")
	}
	value = 85
	e.Observe(monitoring.Snapshot{Timestamp: 5, CPUPercent: &value}, time.Unix(5, 0))
	if x := e.Events(); len(x) != 2 || x[1].Active {
		t.Fatal(x)
	}
	e.Observe(monitoring.Snapshot{Timestamp: 6}, time.Unix(6, 0))
	if len(e.Events()) != 2 {
		t.Fatal("missing data changed alert")
	}
}
func TestThresholdAndStale(t *testing.T) {
	e := New()
	if e.SetConfig(Config{CPU: math.NaN(), Memory: 90}) == nil || e.SetConfig(Config{CPU: 5, Memory: 90}) == nil {
		t.Fatal("invalid accepted")
	}
	v := 99.0
	for i := int64(1); i < 5; i++ {
		e.Observe(monitoring.Snapshot{Timestamp: i, CPUPercent: &v}, time.Unix(100, 0))
	}
	if len(e.Events()) != 0 {
		t.Fatal("stale data accepted")
	}
}
func TestThermalMissingAndHysteresis(t *testing.T) {
	e := New()
	r := sensors.Result{Available: true, Sensors: []sensors.Sensor{{Type: "Temperature", Identifier: "/cpu/0", Name: "CPU", Value: 90}}}
	e.ObserveThermals(r, time.Unix(1, 0))
	e.ObserveThermals(r, time.Unix(2, 0))
	e.ObserveThermals(sensors.Result{}, time.Unix(3, 0))
	e.ObserveThermals(r, time.Unix(4, 0))
	if len(e.Events()) != 0 {
		t.Fatal("missing sensor did not reset streak")
	}
	e.ObserveThermals(r, time.Unix(5, 0))
	e.ObserveThermals(r, time.Unix(6, 0))
	if len(e.Events()) != 1 || !e.Events()[0].Active {
		t.Fatal(e.Events())
	}
	e.ObserveThermals(sensors.Result{}, time.Unix(7, 0))
	if len(e.Events()) != 1 {
		t.Fatal("missing reading cleared warning")
	}
	r.Sensors[0].Value = 80
	e.ObserveThermals(r, time.Unix(8, 0))
	if len(e.Events()) != 2 || e.Events()[1].Active {
		t.Fatal(e.Events())
	}
}
func TestNvidiaThermalAlertAndMissing(t *testing.T) {
	e := New()
	v := 90.0
	sample := gpu.Result{Devices: []gpu.Device{{UUID: "GPU-1", Name: "test", Temperature: &v}}}
	e.ObserveNvidia(sample, time.Unix(1, 0))
	e.ObserveNvidia(sample, time.Unix(2, 0))
	e.ObserveNvidia(gpu.Result{Error: "offline"}, time.Unix(3, 0))
	e.ObserveNvidia(sample, time.Unix(4, 0))
	if len(e.Events()) != 0 {
		t.Fatal("missing sample did not reset streak")
	}
	e.ObserveNvidia(sample, time.Unix(5, 0))
	e.ObserveNvidia(sample, time.Unix(6, 0))
	if len(e.Events()) != 1 || !e.Events()[0].Active {
		t.Fatal(e.Events())
	}
	e.ObserveNvidia(gpu.Result{Error: "offline"}, time.Unix(7, 0))
	if len(e.Events()) != 1 {
		t.Fatal("missing reading cleared alert")
	}
	v = 80
	e.ObserveNvidia(sample, time.Unix(8, 0))
	if len(e.Events()) != 2 || e.Events()[1].Active {
		t.Fatal(e.Events())
	}
}
