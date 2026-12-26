//go:build windows

package control

import "testing"

func TestWindowsPlanDiscovery(t *testing.T) {
	p, e := Plans()
	if e != nil {
		t.Fatal(e)
	}
	active := 0
	for _, x := range p {
		if x.Active {
			active++
		}
		if validate(x.ID) != nil {
			t.Fatal("invalid system plan ID")
		}
	}
	if active != 1 {
		t.Fatalf("expected one active plan, got %d", active)
	}
	t.Logf("%d power plans discovered", len(p))
}
