package gpu

import (
	"encoding/csv"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Device struct {
	UUID           string   `json:"uuid"`
	Name           string   `json:"name"`
	Temperature    *float64 `json:"temperature"`
	Utilization    *float64 `json:"utilization"`
	ClockMHz       *float64 `json:"clockMHz"`
	MemoryUsedMiB  *float64 `json:"memoryUsedMiB"`
	MemoryTotalMiB *float64 `json:"memoryTotalMiB"`
	PowerWatts     *float64 `json:"powerWatts"`
	PowerLimit     *float64 `json:"powerLimit"`
	PowerMin       *float64 `json:"powerMin"`
	PowerMax       *float64 `json:"powerMax"`
}
type Result struct {
	Devices []Device `json:"devices"`
	Error   string   `json:"error"`
}

func number(s string, min, max float64) *float64 {
	v, e := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < min || v > max {
		return nil
	}
	return &v
}
func parse(data string) ([]Device, error) {
	r := csv.NewReader(strings.NewReader(data))
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = 11
	rows, e := r.ReadAll()
	if e != nil {
		return nil, e
	}
	out := make([]Device, 0, len(rows))
	seen := map[string]bool{}
	for _, v := range rows {
		id := strings.TrimSpace(v[0])
		name := strings.TrimSpace(v[1])
		if !strings.HasPrefix(id, "GPU-") || name == "" || seen[id] {
			return nil, fmt.Errorf("identificação de GPU inválida ou duplicada")
		}
		seen[id] = true
		d := Device{UUID: id, Name: name, Temperature: number(v[2], 0, 150), Utilization: number(v[3], 0, 100), ClockMHz: number(v[4], 0, 10000), MemoryUsedMiB: number(v[5], 0, 1048576), MemoryTotalMiB: number(v[6], 0, 1048576), PowerWatts: number(v[7], 0, 5000), PowerLimit: number(v[8], 0, 5000), PowerMin: number(v[9], 0, 5000), PowerMax: number(v[10], 0, 5000)}
		if d.MemoryUsedMiB != nil && d.MemoryTotalMiB != nil && *d.MemoryUsedMiB > *d.MemoryTotalMiB {
			d.MemoryUsedMiB = nil
		}
		if d.PowerMin != nil && d.PowerMax != nil && *d.PowerMin > *d.PowerMax {
			d.PowerMin = nil
			d.PowerMax = nil
		}
		out = append(out, d)
	}
	return out, nil
}
