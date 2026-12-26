//go:build windows

package gpu

import (
	"context"
	"os"
	"testing"
)

func TestNvidiaReadIntegration(t *testing.T) {
	r := Read(context.Background())
	if r.Error != "" {
		t.Skipf("NVIDIA não disponível: %s", r.Error)
	}
	if len(r.Devices) == 0 {
		t.Fatal("consulta retornou lista vazia sem erro")
	}
	t.Logf("GPUs detectadas: %d; temperatura disponível: %t", len(r.Devices), r.Devices[0].Temperature != nil)
}
func TestCancelledQuery(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if r := Read(ctx); r.Error == "" {
		t.Fatal("consulta cancelada não falhou")
	}
}
func TestUniqueTemperaturePhysical(t *testing.T) {
	if os.Getenv("CONTROLMARK_REQUIRE_GPU") != "1" {
		t.Skip("hardware test")
	}
	o, e := ObserveUniqueTemperature(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	if o.QueryCompletedAt.Before(o.QueryStartedAt) {
		t.Fatal("invalid query interval")
	}
	t.Logf("observação NVIDIA: %.1f C; duração da consulta %s", o.Celsius, o.QueryCompletedAt.Sub(o.QueryStartedAt))
}
