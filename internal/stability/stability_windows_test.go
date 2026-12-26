//go:build windows

package stability

import (
	"context"
	"controlmark/internal/gpu"
	"controlmark/internal/thermal"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Test only: nvidia-smi provides observation time, not the sensor's own timestamp.
// This does not establish production-grade freshness or multi-GPU identity.
type nvidiaObservedSource struct{ id string }

func (s nvidiaObservedSource) Read(ctx context.Context) ([]thermal.Reading, error) {
	o, err := gpu.ObserveUniqueTemperature(ctx)
	if err != nil {
		return nil, err
	}
	if o.UUID != s.id {
		return nil, fmt.Errorf("GPU identity changed")
	}
	return []thermal.Reading{{SensorID: s.id, Celsius: o.Celsius, CapturedAt: o.QueryStartedAt}}, nil
}
func TestGPUWorkerWithPhysicalNvidia(t *testing.T) {
	if os.Getenv("CONTROLMARK_REQUIRE_GPU") != "1" {
		t.Skip("requires explicit hardware test")
	}
	r := gpu.Read(context.Background())
	if r.Error != "" || len(r.Devices) != 1 || r.Devices[0].Temperature == nil {
		t.Fatalf("single GPU telemetry required: %s", r.Error)
	}
	d := r.Devices[0]
	if *d.Temperature >= 70 {
		t.Skip("GPU already warm; hardware test not started")
	}
	p := buildWorker(t)
	e := RunGPU(context.Background(), nvidiaObservedSource{d.UUID}, p, GPUConfig{SensorID: d.UUID, LimitC: 80, Duration: 1500 * time.Millisecond, Adapter: d.Name, VendorID: 0x10de})
	if e != nil {
		t.Fatalf("GPU workload or temperature monitor failed: %v", e)
	}
	t.Logf("short workload executed with NVIDIA temperature observations; initial temperature %.1f C", *d.Temperature)
}
func TestGPUWorkerStopsOnSimulatedHeat(t *testing.T) {
	if os.Getenv("CONTROLMARK_REQUIRE_GPU") != "1" {
		t.Skip("requires explicit hardware test")
	}
	r := gpu.Read(context.Background())
	if r.Error != "" || len(r.Devices) != 1 || r.Devices[0].Temperature == nil {
		t.Fatal("single GPU required")
	}
	d := r.Devices[0]
	if *d.Temperature >= 70 {
		t.Skip("GPU already warm")
	}
	p := buildWorker(t)
	var calls atomic.Int32
	src := testSource(func(context.Context) ([]thermal.Reading, error) {
		temp := 50.0
		if calls.Add(1) > 1 {
			temp = 90
		}
		return []thermal.Reading{{SensorID: d.UUID, Celsius: temp, CapturedAt: time.Now()}}, nil
	})
	start := time.Now()
	e := RunGPU(context.Background(), src, p, GPUConfig{SensorID: d.UUID, LimitC: 80, Duration: 5 * time.Second, Adapter: d.Name, VendorID: 0x10de})
	if e == nil || !strings.Contains(e.Error(), "limite térmico") || time.Since(start) > 4*time.Second {
		t.Fatalf("GPU worker not stopped promptly: %v", e)
	}
}
