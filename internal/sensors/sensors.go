package sensors

import "math"

type Sensor struct {
	Name       string  `json:"name"`
	Identifier string  `json:"identifier"`
	Parent     string  `json:"parent"`
	Type       string  `json:"type"`
	Value      float64 `json:"value"`
}
type Result struct {
	Available bool     `json:"available"`
	Sensors   []Sensor `json:"sensors"`
	Message   string   `json:"message"`
}

func valid(s Sensor) bool {
	if math.IsNaN(s.Value) || math.IsInf(s.Value, 0) {
		return false
	}
	switch s.Type {
	case "Temperature":
		return s.Value >= -40 && s.Value <= 150
	case "Load", "Control", "Level":
		return s.Value >= 0 && s.Value <= 100
	case "Fan", "Clock", "Power", "Voltage", "Data", "SmallData", "Throughput", "Current", "Energy", "Factor":
		return s.Value >= 0
	}
	return false
}
