package main

import (
	"context"
	"testing"
)

func TestRAMRequiresCompletedVerification(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := runMemory(ctx); err == nil {
		t.Fatal("cancelled workload claimed a complete pass")
	}
}
