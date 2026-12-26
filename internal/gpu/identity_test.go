package gpu

import (
	"github.com/go-mswin/d3d11/dxgi"
	"testing"
)

func TestMatchUniqueNvidia(t *testing.T) {
	n := []Device{{UUID: "GPU-1", Name: "NVIDIA Test"}}
	a := []dxgi.AdapterDesc{{Description: "NVIDIA Test", VendorID: 0x10de}}
	if _, e := MatchUniqueNvidia(a, n); e != nil {
		t.Fatal(e)
	}
	if _, e := MatchUniqueNvidia(append(a, a[0]), n); e == nil {
		t.Fatal("ambiguous adapters accepted")
	}
	if _, e := MatchUniqueNvidia(a, append(n, n[0])); e == nil {
		t.Fatal("ambiguous devices accepted")
	}
	a[0].Description = "Other"
	if _, e := MatchUniqueNvidia(a, n); e == nil {
		t.Fatal("mismatch accepted")
	}
}
