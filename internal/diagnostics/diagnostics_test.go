package diagnostics

import (
	"controlmark/internal/gpu"
	"controlmark/internal/monitoring"
	"testing"
	"time"
)

func TestFindingsSustainedAndStale(t *testing.T) {
	e := New()
	v := 95.0
	low := 20.0
	now := time.Unix(100, 0)
	for i := 0; i < 6; i++ {
		ts := now.Add(time.Duration(i) * 10 * time.Second)
		e.Observe(ts, monitoring.Snapshot{Timestamp: ts.Unix(), CPUPercent: &v, MemoryPercent: &low}, gpu.Result{Devices: []gpu.Device{{UUID: "GPU-1", Name: "GPU", Utilization: &v}}}, nil)
	}
	f := e.Findings(now.Add(50 * time.Second))
	if f[0].State != "possível limitação" || f[1].State != "sem sinal sustentado" || f[2].State != "possível limitação" || f[3].State != "dados insuficientes" {
		t.Fatal(f)
	}
	if e.Findings(now.Add(90 * time.Second))[0].State != "dados insuficientes" {
		t.Fatal("stale data accepted")
	}
}
func TestMissingDoesNotBecomeZero(t *testing.T) {
	e := New()
	now := time.Unix(100, 0)
	for i := 0; i < 6; i++ {
		ts := now.Add(time.Duration(i) * 10 * time.Second)
		e.Observe(ts, monitoring.Snapshot{Timestamp: ts.Unix()}, gpu.Result{Error: "offline"}, nil)
	}
	for _, f := range e.Findings(now.Add(50 * time.Second)) {
		if f.State != "dados insuficientes" {
			t.Fatal(f)
		}
	}
}
func TestPickSystemDisk(t *testing.T) {
	if v := pickSystemDisk([]DiskCounter{{"0 D:", 2}, {"1 C:", 95}}); v == nil || *v != 95 {
		t.Fatal(v)
	}
	if pickSystemDisk([]DiskCounter{{"0 C:", 10}, {"1 C:", 10}}) != nil {
		t.Fatal("ambiguous mapping")
	}
	if pickSystemDisk([]DiskCounter{{"_Total", 100}}) != nil {
		t.Fatal("aggregate is not C:")
	}
}
func TestDiskActivitySignal(t *testing.T) {
	e := New()
	v := 95.0
	now := time.Unix(100, 0)
	for i := 0; i < 6; i++ {
		ts := now.Add(time.Duration(i) * 10 * time.Second)
		e.Observe(ts, monitoring.Snapshot{Timestamp: ts.Unix()}, gpu.Result{Error: "offline"}, &v)
	}
	f := e.Findings(now.Add(50 * time.Second))
	if f[len(f)-1].State != "possível limitação" {
		t.Fatal(f)
	}
}
func TestDiskSnapshotNotCountedTwice(t *testing.T) {
	now := time.Now()
	v := 95.0
	d := DiskCollector{value: &v, at: now}
	if d.Snapshot(now) == nil {
		t.Fatal("fresh reading missing")
	}
	if d.Snapshot(now) != nil {
		t.Fatal("reading reused")
	}
	d.at = now.Add(time.Second)
	if d.Snapshot(now.Add(time.Second)) == nil {
		t.Fatal("new reading missing")
	}
}
func TestRepeatedSystemSnapshotDoesNotCountTwice(t *testing.T) {
	e := New()
	now := time.Unix(100, 0)
	v := 95.0
	for i := 0; i < 6; i++ {
		ts := now.Add(time.Duration(i) * 10 * time.Second)
		stamp := ts.Unix()
		if i == 1 {
			stamp = now.Unix()
		}
		e.Observe(ts, monitoring.Snapshot{Timestamp: stamp, CPUPercent: &v, MemoryPercent: &v}, gpu.Result{Error: "offline"}, nil)
	}
	f := e.Findings(now.Add(50 * time.Second))
	if f[0].State != "dados insuficientes" || f[1].State != "dados insuficientes" {
		t.Fatal(f)
	}
}
