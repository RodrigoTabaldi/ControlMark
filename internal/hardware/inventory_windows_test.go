package hardware

import "testing"

func TestDiscoverReturnsStatus(t *testing.T) {
	v := Discover()
	t.Logf("GPU count: %d, battery count: %d, board reported: %v, errors: %v", len(v.GPUs), len(v.Batteries), v.Board.Product != "", v.Errors)
	if v.GPUs == nil || v.Batteries == nil || v.Errors == nil {
		t.Fatal("inventory status must be initialized")
	}
}
