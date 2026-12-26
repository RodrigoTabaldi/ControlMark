//go:build windows

package diagnostics

import "testing"

func TestDiskCounterSystem(t *testing.T) {
	v := readDiskCounter()
	if v == nil {
		t.Skip("contador do disco C: indisponível ou ambíguo")
	}
	t.Logf("PercentDiskTime C: %.1f", *v)
}
