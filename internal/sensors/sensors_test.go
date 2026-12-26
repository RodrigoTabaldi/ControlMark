package sensors

import (
	"math"
	"testing"
)

func TestValid(t *testing.T) {
	for _, x := range []struct {
		s    Sensor
		want bool
	}{{Sensor{Type: "Temperature", Value: 85}, true}, {Sensor{Type: "Temperature", Value: 200}, false}, {Sensor{Type: "Load", Value: 101}, false}, {Sensor{Type: "Fan", Value: math.NaN()}, false}, {Sensor{Type: "unknown", Value: 1}, false}} {
		if valid(x.s) != x.want {
			t.Errorf("%+v", x)
		}
	}
}
