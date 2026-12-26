//go:build windows

package benchmark

import (
	"context"
	"controlmark/internal/gpu"
	"os"
	"strings"
	"testing"
)

func TestGPUComputeHardware(t *testing.T) {
	r, e := GPUCompute(context.Background())
	if e != nil {
		if os.Getenv("CONTROLMARK_REQUIRE_GPU") == "1" {
			t.Fatalf("GPU Direct3D obrigatória falhou: %v", e)
		}
		t.Skipf("GPU Direct3D não disponível: %v", e)
	}
	if r.Elements != gpuElements || r.Seconds <= 0 || r.Adapter == "" || r.Trials != 5 || r.MinSeconds > r.Seconds || r.MaxSeconds < r.Seconds {
		t.Fatalf("invalid result: %+v", r)
	}
	t.Logf("adaptador=%s; elementos=%d; segundos=%f", r.Adapter, r.Elements, r.Seconds)
}
func TestGPUComputeRejectsWrongAdapter(t *testing.T) {
	if os.Getenv("CONTROLMARK_REQUIRE_GPU") != "1" {
		t.Skip("hardware test")
	}
	_, e := GPUComputeForAdapter(context.Background(), "nonexistent-adapter", 0x10de)
	if e == nil || !strings.Contains(e.Error(), "não corresponde") {
		t.Fatalf("unexpected result: %v", e)
	}
}
func TestGPUComputeRejectsWrongUUID(t *testing.T) {
	if os.Getenv("CONTROLMARK_REQUIRE_GPU") != "1" {
		t.Skip("hardware test")
	}
	d, e := gpu.UniqueNvidia(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	_, e = GPUComputeForDevice(context.Background(), d.Name, 0x10de, "GPU-incorrect")
	if e == nil || !strings.Contains(e.Error(), "identidade da GPU não corresponde") {
		t.Fatalf("unexpected result: %v", e)
	}
}
