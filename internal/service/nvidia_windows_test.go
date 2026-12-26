//go:build windows

package service

import (
	"context"
	"controlmark/internal/gpu"
	"os"
	"testing"
)

func TestNvidiaDriverReadOnlyHardware(t *testing.T) {
	if os.Getenv("CONTROLMARK_REQUIRE_GPU") != "1" {
		t.Skip("hardware test")
	}
	r := gpu.Read(context.Background())
	if r.Error != "" || len(r.Devices) != 1 {
		t.Fatalf("single NVIDIA device required: %s", r.Error)
	}
	b, e := newNvidiaDriver().Bounds(r.Devices[0].UUID)
	if e != nil {
		t.Skipf("power limits unavailable: %v", e)
	}
	t.Logf("NVIDIA driver reports min %.1f W, current %.1f W, max %.1f W; no settings changed", b.MinimumWatts, b.CurrentWatts, b.MaximumWatts)
}
