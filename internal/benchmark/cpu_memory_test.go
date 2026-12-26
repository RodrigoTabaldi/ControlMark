package benchmark

import (
	"context"
	"testing"
)

func TestCPUWorkload(t *testing.T) {
	a, e := CPU(context.Background(), 5000000)
	if e != nil || a.Iterations != 5000000 || a.IterationsPerSecond <= 0 {
		t.Fatalf("%+v %v", a, e)
	}
	b, e := CPU(context.Background(), 5000000)
	if e != nil || a.Checksum != b.Checksum {
		t.Fatal("workload is not reproducible")
	}
	if _, e = CPU(context.Background(), 5000001); e == nil {
		t.Fatal("invalid count accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = CPU(ctx, 5000000); e == nil {
		t.Fatal("cancellation ignored")
	}
}
func TestMemoryCopy(t *testing.T) {
	r, e := MemoryCopy(context.Background(), 32*1024*1024, 4)
	if e != nil {
		t.Fatal(e)
	}
	if r.Bytes != 128*1024*1024 || r.BytesPerSecond <= 0 {
		t.Fatal(r)
	}
	if _, e = MemoryCopy(context.Background(), 33*1024*1024, 1); e == nil {
		t.Fatal("size limit ignored")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = MemoryCopy(ctx, 1024, 1); e == nil {
		t.Fatal("cancellation ignored")
	}
}
