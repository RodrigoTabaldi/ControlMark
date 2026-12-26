package control

import "testing"

func TestParsePlans(t *testing.T) {
	p := parsePlans("GUID: 381b4222-f694-41f0-9685-ff5bb260df2e  (Equilibrado) *\nGUID: 8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c (Alto desempenho)\n")
	if len(p) != 2 || !p[0].Active || p[1].Active || p[1].Name != "Alto desempenho" {
		t.Fatal(p)
	}
}
func TestValidate(t *testing.T) {
	if validate("381b4222-f694-41f0-9685-ff5bb260df2e") != nil || validate("x & calc.exe") == nil {
		t.Fatal("invalid validation")
	}
}
