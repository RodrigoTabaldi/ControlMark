package service

import (
	"context"
	"controlmark/internal/control"
	"controlmark/internal/gpu"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

const id = "GPU-12345678-1234-1234-1234-123456789abc"

func fp(v float64) *float64 { return &v }
func TestNvidiaDriverValidatesBeforeCommand(t *testing.T) {
	calls := 0
	d := nvidiaDriver{read: func(context.Context) gpu.Result {
		return gpu.Result{Devices: []gpu.Device{{UUID: id, PowerMin: fp(45), PowerMax: fp(75), PowerLimit: fp(70)}}}
	}, run: func(ctx context.Context, args ...string) error {
		calls++
		if len(args) != 4 || args[0] != "-i" || args[1] != id || args[2] != "-pl" || args[3] != "55.000" {
			t.Fatalf("unexpected arguments: %v", args)
		}
		return nil
	}}
	if d.SetPowerWatts(id, 55) != nil || calls != 1 {
		t.Fatal("valid request failed")
	}
	if d.SetPowerWatts(id, 80) == nil || d.SetPowerWatts("GPU-invalid", 55) == nil || calls != 1 {
		t.Fatal("invalid request reached command")
	}
}
func TestNvidiaDriverRejectsMissingAndDuplicate(t *testing.T) {
	d := nvidiaDriver{read: func(context.Context) gpu.Result { return gpu.Result{Devices: []gpu.Device{{UUID: id}, {UUID: id}}} }}
	if _, e := d.Bounds(id); e == nil {
		t.Fatal("duplicate accepted")
	}
	d.read = func(context.Context) gpu.Result { return gpu.Result{Devices: []gpu.Device{{UUID: id}}} }
	if _, e := d.Bounds(id); e == nil {
		t.Fatal("missing limits accepted")
	}
}
func TestTransactionUsesJournalBeforeDriverCommand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recovery.json")
	current := 70.0
	calls := 0
	d := &nvidiaDriver{read: func(context.Context) gpu.Result {
		return gpu.Result{Devices: []gpu.Device{{UUID: id, PowerMin: fp(45), PowerMax: fp(75), PowerLimit: fp(current)}}}
	}, run: func(ctx context.Context, args ...string) error {
		if _, e := os.Stat(path); e != nil {
			t.Fatal("driver called before journal persisted", e)
		}
		v, e := strconv.ParseFloat(args[3], 64)
		if e != nil {
			t.Fatal(e)
		}
		current = v
		calls++
		return nil
	}}
	tx := control.NewGPUTransaction(d, path)
	if e := tx.Reduce(id, 55); e != nil {
		t.Fatal(e)
	}
	if e := tx.Restore(); e != nil {
		t.Fatal(e)
	}
	if calls != 2 || current != 70 {
		t.Fatalf("calls=%d current=%v", calls, current)
	}
	if _, e := os.Stat(path); !os.IsNotExist(e) {
		t.Fatal("journal remains")
	}
}
