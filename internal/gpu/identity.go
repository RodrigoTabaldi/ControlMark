package gpu

import (
	"context"
	"fmt"
	"github.com/go-mswin/d3d11/dxgi"
)

func MatchUniqueNvidia(adapters []dxgi.AdapterDesc, devices []Device) (Device, error) {
	var hw []dxgi.AdapterDesc
	for _, a := range adapters {
		if !a.Software() {
			hw = append(hw, a)
		}
	}
	if len(hw) != 1 || len(devices) != 1 {
		return Device{}, fmt.Errorf("identidade ambígua: requer um único adaptador físico e uma GPU NVIDIA")
	}
	a, d := hw[0], devices[0]
	if a.VendorID != 0x10de || a.Description == "" || a.Description != d.Name || d.UUID == "" {
		return Device{}, fmt.Errorf("adaptador Direct3D não corresponde à GPU NVIDIA")
	}
	return d, nil
}
func UniqueNvidia(ctx context.Context) (Device, error) {
	f, e := dxgi.CreateFactory1()
	if e != nil {
		return Device{}, e
	}
	defer f.Close()
	adapters, e := f.Adapters()
	if e != nil {
		return Device{}, e
	}
	n := Read(ctx)
	if n.Error != "" {
		return Device{}, fmt.Errorf("%s", n.Error)
	}
	return MatchUniqueNvidia(adapters, n.Devices)
}
