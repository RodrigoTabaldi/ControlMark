package stability

import (
	"context"
	"controlmark/internal/thermal"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type testSource func(context.Context) ([]thermal.Reading, error)

func (f testSource) Read(ctx context.Context) ([]thermal.Reading, error) { return f(ctx) }
func buildWorker(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "worker")
	if runtime.GOOS == "windows" {
		p += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", p, "../../cmd/stability-worker")
	cmd.Env = os.Environ()
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatalf("build worker: %v %s", e, out)
	}
	return p
}
func TestBoundedWorkerCompletes(t *testing.T) {
	p := buildWorker(t)
	source := testSource(func(context.Context) ([]thermal.Reading, error) {
		return []thermal.Reading{{SensorID: "cpu", Celsius: 50, CapturedAt: time.Now()}}, nil
	})
	e := RunCPU(context.Background(), source, p, CPUConfig{"cpu", 80, 200 * time.Millisecond, 1})
	if e != nil {
		t.Fatal(e)
	}
}
func TestThermalStopTerminatesWorker(t *testing.T) {
	p := buildWorker(t)
	var calls atomic.Int32
	source := testSource(func(context.Context) ([]thermal.Reading, error) {
		v := 50.0
		if calls.Add(1) > 1 {
			v = 90
		}
		return []thermal.Reading{{SensorID: "cpu", Celsius: v, CapturedAt: time.Now()}}, nil
	})
	start := time.Now()
	e := RunCPU(context.Background(), source, p, CPUConfig{"cpu", 80, 10 * time.Second, 1})
	if e == nil || !strings.Contains(e.Error(), "limite térmico") || time.Since(start) > 5*time.Second {
		t.Fatalf("worker not stopped promptly: %v", e)
	}
}
func TestUnavailableSensorBlocksWork(t *testing.T) {
	source := testSource(func(context.Context) ([]thermal.Reading, error) { return nil, errors.New("offline") })
	e := RunCPU(context.Background(), source, "nonexistent-executable", CPUConfig{"cpu", 80, time.Second, 1})
	if e == nil || !strings.Contains(e.Error(), "sensor indisponível") {
		t.Fatal(e)
	}
}
func TestBadConfigRejected(t *testing.T) {
	source := testSource(func(context.Context) ([]thermal.Reading, error) { return nil, nil })
	if RunCPU(context.Background(), source, "dummy", CPUConfig{"cpu", 86, time.Second, 1}) == nil {
		t.Fatal("invalid temperature accepted")
	}
}
func TestSensorTimeoutTerminatesWorker(t *testing.T) {
	p := buildWorker(t)
	var calls atomic.Int32
	source := testSource(func(ctx context.Context) ([]thermal.Reading, error) {
		if calls.Add(1) == 1 {
			return []thermal.Reading{{SensorID: "cpu", Celsius: 50, CapturedAt: time.Now()}}, nil
		}
		<-ctx.Done()
		return nil, ctx.Err()
	})
	start := time.Now()
	e := RunCPU(context.Background(), source, p, CPUConfig{"cpu", 80, 10 * time.Second, 1})
	if e == nil || time.Since(start) > 5*time.Second {
		t.Fatalf("worker not stopped after sensor timeout: %v", e)
	}
}
func TestRAMWorkerWithGuard(t *testing.T) {
	p := buildWorker(t)
	source := testSource(func(context.Context) ([]thermal.Reading, error) {
		return []thermal.Reading{{SensorID: "cpu", Celsius: 50, CapturedAt: time.Now()}}, nil
	})
	if e := RunRAM(context.Background(), source, p, CPUConfig{"cpu", 80, time.Second, 1}); e != nil {
		t.Fatal(e)
	}
}
func TestRAMWorkerStopsOnSensorFailure(t *testing.T) {
	p := buildWorker(t)
	var calls atomic.Int32
	source := testSource(func(context.Context) ([]thermal.Reading, error) {
		if calls.Add(1) > 1 {
			return nil, errors.New("sensor disconnected")
		}
		return []thermal.Reading{{SensorID: "cpu", Celsius: 50, CapturedAt: time.Now()}}, nil
	})
	start := time.Now()
	e := RunRAM(context.Background(), source, p, CPUConfig{"cpu", 80, 10 * time.Second, 1})
	if e == nil || !strings.Contains(e.Error(), "sensor indisponível") || time.Since(start) > 5*time.Second {
		t.Fatalf("RAM worker was not stopped: %v", e)
	}
}
func TestGPUUnavailableSensorBlocksWorker(t *testing.T) {
	source := testSource(func(context.Context) ([]thermal.Reading, error) { return nil, errors.New("offline") })
	e := RunGPU(context.Background(), source, "missing-worker", GPUConfig{SensorID: "gpu", LimitC: 80, Duration: time.Second, Adapter: "NVIDIA test", VendorID: 0x10de})
	if e == nil || !strings.Contains(e.Error(), "sensor indisponível") {
		t.Fatal(e)
	}
}
func TestGPURejectsLongRun(t *testing.T) {
	source := testSource(func(context.Context) ([]thermal.Reading, error) { return nil, nil })
	if e := RunGPU(context.Background(), source, "missing-worker", GPUConfig{SensorID: "gpu", LimitC: 80, Duration: 6 * time.Second, Adapter: "test", VendorID: 0x10de}); e == nil {
		t.Fatal("long run accepted")
	}
}
