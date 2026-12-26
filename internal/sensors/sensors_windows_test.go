//go:build windows

package sensors

import "testing"

func TestWindowsProviderStatus(t *testing.T) {
	r := Read()
	if r.Sensors == nil || r.Message == "" {
		t.Fatal("missing explicit provider status")
	}
	t.Logf("provider available: %v, sensors: %d", r.Available, len(r.Sensors))
}
