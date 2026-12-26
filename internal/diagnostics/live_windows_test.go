//go:build windows

package diagnostics

import (
	"context"
	"controlmark/internal/gpu"
	"controlmark/internal/monitoring"
	"os"
	"testing"
	"time"
)

func TestLiveObservationWindow(t *testing.T) {
	if os.Getenv("CONTROLMARK_LIVE_DIAGNOSTICS") != "1" {
		t.Skip("requires one-minute live observation")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 85*time.Second)
	defer cancel()
	c := monitoring.NewCollector()
	c.Start(ctx)
	d := &DiskCollector{}
	d.Start(ctx)
	e := New()
	time.Sleep(3 * time.Second)
	for i := 0; i < 6; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			case <-time.After(11 * time.Second):
			}
		}
		g := gpu.Read(ctx)
		now := time.Now()
		e.Observe(now, c.Snapshot(), g, d.Snapshot(now))
	}
	out := e.Findings(time.Now())
	if len(out) < 4 {
		t.Fatal(out)
	}
	if out[0].State == "dados insuficientes" || out[1].State == "dados insuficientes" {
		t.Fatalf("CPU/RAM sem seis amostras válidas: %+v", out)
	}
	for _, f := range out {
		t.Logf("%s: %s", f.Component, f.State)
	}
}
