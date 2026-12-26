//go:build windows

package hardware

import (
	"fmt"
	"github.com/yusufpapurcu/wmi"
)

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
	result := Inventory{GPUs: []GPU{}, Batteries: []Battery{}, Errors: []string{}}
	var gpu []struct {
		Name                 string
		AdapterCompatibility string
		DriverVersion        string
		AdapterRAM           uint32
		Status               string
	}
	if err := wmi.Query("SELECT Name, AdapterCompatibility, DriverVersion, AdapterRAM, Status FROM Win32_VideoController", &gpu); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("GPU: %v", err))
	} else {
		for _, v := range gpu {
			result.GPUs = append(result.GPUs, GPU{v.Name, v.AdapterCompatibility, v.DriverVersion, uint64(v.AdapterRAM), v.Status})
		}
	}
	var board []struct {
		Manufacturer string
		Product      string
	}
	if err := wmi.Query("SELECT Manufacturer, Product FROM Win32_BaseBoard", &board); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Placa-mãe: %v", err))
	} else if len(board) > 0 {
		result.Board.Manufacturer = board[0].Manufacturer
		result.Board.Product = board[0].Product
	}
	var bios []struct{ SMBIOSBIOSVersion string }
	if err := wmi.Query("SELECT SMBIOSBIOSVersion FROM Win32_BIOS", &bios); err == nil && len(bios) > 0 {
		result.Board.BIOS = bios[0].SMBIOSBIOSVersion
	}
	var battery []struct {
		Name                     string
		EstimatedChargeRemaining *uint16
		BatteryStatus            uint16
		EstimatedRunTime         *uint32
	}
	if err := wmi.Query("SELECT Name, EstimatedChargeRemaining, BatteryStatus, EstimatedRunTime FROM Win32_Battery", &battery); err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Bateria: %v", err))
	} else {
		for _, v := range battery {
			runtime := v.EstimatedRunTime
			if runtime != nil && *runtime == 71582788 {
				runtime = nil
			}
			result.Batteries = append(result.Batteries, Battery{v.Name, v.EstimatedChargeRemaining, v.BatteryStatus, runtime})
		}
	}
	return result
}
