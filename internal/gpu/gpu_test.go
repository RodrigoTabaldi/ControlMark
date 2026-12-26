package gpu

import (
	"math"
	"testing"
)

func TestParse(t *testing.T) {
	v, e := parse("GPU-123, GPU Test, 45, 30, 1200, 100, 200, [N/A], 75, 45, 75\nGPU-456, Second, 60, 100, 900, 201, 200, 20, 75, 90, 40\n")
	if e != nil || len(v) != 2 || v[0].Temperature == nil || *v[0].Temperature != 45 || v[0].PowerWatts != nil || v[1].MemoryUsedMiB != nil || v[0].PowerMin == nil || *v[0].PowerMin != 45 || v[1].PowerMin != nil || v[1].PowerMax != nil {
		t.Fatalf("%+v %v", v, e)
	}
	if _, e = parse("GPU-123, GPU, 1, 2\n"); e == nil {
		t.Fatal("invalid fields accepted")
	}
	if _, e = parse("GPU-a, x, 1, 2, 3, 4, 5, 6, 7, 8, 9\nGPU-a, x, 1, 2, 3, 4, 5, 6, 7, 8, 9\n"); e == nil {
		t.Fatal("duplicate accepted")
	}
	if number("NaN", 0, 100) != nil || number("101", 0, 100) != nil || number("+Inf", 0, 100) != nil || math.IsNaN(*number("1", 0, 100)) {
		t.Fatal("invalid number")
	}
}
