//go:build windows

package sensors

import "github.com/yusufpapurcu/wmi"

func Read() Result {
	var rows []struct {
		Name       string
		Identifier string
		Parent     string
		SensorType string
		Value      *float32
	}
	err := wmi.QueryNamespace("SELECT Name, Identifier, Parent, SensorType, Value FROM Sensor", &rows, `root\LibreHardwareMonitor`)
	if err != nil {
		return Result{Sensors: []Sensor{}, Message: "Fonte LibreHardwareMonitor indisponível; requer aplicativo auxiliar compatível com provedor WMI ativo."}
	}
	out := []Sensor{}
	for _, r := range rows {
		if r.Value == nil {
			continue
		}
		s := Sensor{Name: r.Name, Identifier: r.Identifier, Parent: r.Parent, Type: r.SensorType, Value: float64(*r.Value)}
		if valid(s) {
			out = append(out, s)
		}
	}
	return Result{Available: true, Sensors: out, Message: "Fonte: LibreHardwareMonitor via WMI; valores disponíveis dependem do hardware e das permissões."}
}
