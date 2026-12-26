package monitoring

import "testing"

func TestRate(t *testing.T) {
	if got := rate(200, 100, 2); got == nil || *got != 50 {
		t.Fatal(got)
	}
	if rate(10, 20, 1) != nil || rate(20, 10, 0) != nil {
		t.Fatal("invalid rate must be unavailable")
	}
}
func TestSnapshotIsIsolated(t *testing.T) {
	c := NewCollector()
	c.current.Errors = []string{"original"}
	s := c.Snapshot()
	s.Errors[0] = "modified"
	if c.Snapshot().Errors[0] != "original" {
		t.Fatal("snapshot shared mutable data")
	}
}
