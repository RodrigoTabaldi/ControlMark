package benchmark

import (
	"context"
	"testing"
)

func TestGPUComputeCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := GPUCompute(ctx); err == nil {
		t.Fatal("cancellation ignored")
	}
}
