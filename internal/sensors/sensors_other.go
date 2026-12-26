//go:build !windows

package sensors

func Read() Result {
	return Result{Sensors: []Sensor{}, Message: "Fonte de sensores indisponível nesta plataforma."}
}
