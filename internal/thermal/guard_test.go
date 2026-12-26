package thermal

import (
	"math"
	"testing"
	"time"
)

func TestGuardFailClosed(t *testing.T) {
	now := time.Unix(100, 0)
	g, e := NewGuard(map[string]float64{"cpu": 85, "gpu": 80}, 2*time.Second)
	if e != nil {
		t.Fatal(e)
	}
	good := []Reading{{"cpu", 60, now}, {"gpu", 70, now}}
	if e = g.Check(now, good); e != nil {
		t.Fatal(e)
	}
	tests := [][]Reading{nil, good[:1], {{"cpu", 85, now}, {"gpu", 70, now}}, {{"cpu", math.NaN(), now}, {"gpu", 70, now}}, {{"cpu", 60, now.Add(-3 * time.Second)}, {"gpu", 70, now}}, {{"cpu", 60, now.Add(time.Second)}, {"gpu", 70, now}}, {{"cpu", 60, now}, {"cpu", 60, now}, {"gpu", 70, now}}}
	for _, x := range tests {
		if g.Check(now, x) == nil {
			t.Errorf("accepted unsafe readings: %+v", x)
		}
	}
}
func TestGuardConfigIsolation(t *testing.T) {
	limits := map[string]float64{"cpu": 85}
	g, e := NewGuard(limits, time.Second)
	if e != nil {
		t.Fatal(e)
	}
	limits["cpu"] = 100
	now := time.Now()
	if g.Check(now, []Reading{{"cpu", 90, now}}) == nil {
		t.Fatal("configuration aliased")
	}
	if _, e = NewGuard(nil, time.Second); e == nil {
		t.Fatal("missing sensors accepted")
	}
	if _, e = NewGuard(limits, 6*time.Second); e == nil {
		t.Fatal("excessive age accepted")
	}
}
