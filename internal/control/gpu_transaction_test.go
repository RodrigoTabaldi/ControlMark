package control

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type fakeGPUDriver struct {
	b      GPUPowerBounds
	fail   bool
	ignore bool
	writes int
}

func (f *fakeGPUDriver) Bounds(id string) (GPUPowerBounds, error) { return f.b, nil }
func (f *fakeGPUDriver) SetPowerWatts(id string, v float64) error {
	f.writes++
	if f.fail {
		return errors.New("driver failed")
	}
	if !f.ignore {
		f.b.CurrentWatts = v
	}
	return nil
}
func TestGPUTransactionRecoveryAcrossRestart(t *testing.T) {
	p := filepath.Join(t.TempDir(), "gpu.json")
	d := &fakeGPUDriver{b: GPUPowerBounds{"GPU-test", 45, 75, 70}}
	tx := NewGPUTransaction(d, p)
	if e := tx.Reduce("GPU-test", 55); e != nil {
		t.Fatal(e)
	}
	if d.b.CurrentWatts != 55 {
		t.Fatal(d.b)
	}
	tx = NewGPUTransaction(d, p)
	if e := tx.Reduce("GPU-test", 50); e == nil {
		t.Fatal("pending recovery overwritten")
	}
	if e := tx.Restore(); e != nil {
		t.Fatal(e)
	}
	if d.b.CurrentWatts != 70 {
		t.Fatal(d.b)
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("journal retained", e)
	}
}
func TestGPUTransactionFailureRetainsJournal(t *testing.T) {
	p := filepath.Join(t.TempDir(), "gpu.json")
	d := &fakeGPUDriver{b: GPUPowerBounds{"GPU-test", 45, 75, 70}, fail: true}
	tx := NewGPUTransaction(d, p)
	if e := tx.Reduce("GPU-test", 55); e == nil {
		t.Fatal("failure ignored")
	}
	if _, e := os.Stat(p); e != nil {
		t.Fatal(e)
	}
	d.fail = false
	if e := tx.Restore(); e != nil {
		t.Fatal(e)
	}
}
func TestGPUTransactionRejectsInvalidWithoutWrites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "gpu.json")
	d := &fakeGPUDriver{b: GPUPowerBounds{"GPU-test", 45, 75, 70}}
	tx := NewGPUTransaction(d, p)
	if tx.Reduce("GPU-test", 74) == nil || tx.Reduce("other", 55) == nil || d.writes != 0 {
		t.Fatal("invalid operation was attempted")
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("unexpected journal")
	}
}
func TestGPUTransactionUnconfirmedRestoreKeepsJournal(t *testing.T) {
	p := filepath.Join(t.TempDir(), "gpu.json")
	d := &fakeGPUDriver{b: GPUPowerBounds{"GPU-test", 45, 75, 70}}
	tx := NewGPUTransaction(d, p)
	if e := tx.Reduce("GPU-test", 55); e != nil {
		t.Fatal(e)
	}
	d.ignore = true
	if e := tx.Restore(); e == nil {
		t.Fatal("unconfirmed restore accepted")
	}
	if _, e := os.Stat(p); e != nil {
		t.Fatal("recovery lost", e)
	}
}
func TestGPUTransactionCorruptJournalNeverWrites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "gpu.json")
	if e := os.WriteFile(p, []byte("corrupt"), 0600); e != nil {
		t.Fatal(e)
	}
	d := &fakeGPUDriver{b: GPUPowerBounds{"GPU-test", 45, 75, 70}}
	tx := NewGPUTransaction(d, p)
	if tx.Restore() == nil || d.writes != 0 {
		t.Fatal("corrupt journal caused a driver call")
	}
}
