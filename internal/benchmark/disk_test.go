package benchmark

import (
	"context"
	"os"
	"testing"
)

func TestSequentialAndCleanup(t *testing.T) {
	dir := t.TempDir()
	r, e := Sequential(context.Background(), dir, MaxBytes)
	if e != nil {
		t.Fatal(e)
	}
	if r.SizeBytes != MaxBytes || r.WriteBytesPerSec <= 0 || r.ReadBytesPerSec <= 0 {
		t.Fatal(r)
	}
	files, e := os.ReadDir(dir)
	if e != nil || len(files) != 0 {
		t.Fatalf("temporary files remain: %v %v", files, e)
	}
}
func TestInvalidAndCancelled(t *testing.T) {
	dir := t.TempDir()
	if _, e := Sequential(context.Background(), dir, MaxBytes+1); e == nil {
		t.Fatal("size not validated")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := Sequential(ctx, dir, 1024); e == nil {
		t.Fatal("cancel not honored")
	}
	files, _ := os.ReadDir(dir)
	if len(files) > 0 {
		t.Fatal("temporary file leaked")
	}
}
