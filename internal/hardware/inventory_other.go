//go:build !windows

package hardware

type GPU struct {
	Name         string `json:"name"`
	Manufacturer string `json:"manufacturer"`
	Driver       string `json:"driver"`
	AdapterRAM   uint64 `json:"adapterRam"`
	Status       string `json:"status"`
}
type Board struct {
	Manufacturer string `json:"manufacturer"`
	Product      string `json:"product"`
	BIOS         string `json:"bios"`
}
type Battery struct {
	Name           string  `json:"name"`
	Charge         *uint16 `json:"charge"`
	Status         uint16  `json:"status"`
	RuntimeMinutes *uint32 `json:"runtimeMinutes"`
}
type Inventory struct {
	GPUs      []GPU     `json:"gpus"`
	Board     Board     `json:"board"`
	Batteries []Battery `json:"batteries"`
	Errors    []string  `json:"errors"`
}

func Discover() Inventory {
	return Inventory{Errors: []string{"Inventário WMI disponível apenas no Windows"}}
}
