// Package service contains building blocks for a future privileged service.
// It does not currently expose an IPC server or a user-accessible control.
package service

import (
	"context"
	"controlmark/internal/control"
	"controlmark/internal/gpu"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"time"
)

var nvidiaUUID = regexp.MustCompile(`^GPU-[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type nvidiaDriver struct {
	read func(context.Context) gpu.Result
	run  func(context.Context, ...string) error
}

func (d *nvidiaDriver) Bounds(id string) (control.GPUPowerBounds, error) {
	var b control.GPUPowerBounds
	if !nvidiaUUID.MatchString(id) {
		return b, fmt.Errorf("identificador NVIDIA inválido")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	r := d.read(ctx)
	if r.Error != "" {
		return b, fmt.Errorf("consulta NVIDIA indisponível: %s", r.Error)
	}
	if ctx.Err() != nil {
		return b, ctx.Err()
	}
	var found *gpu.Device
	for i := range r.Devices {
		if r.Devices[i].UUID == id {
			if found != nil {
				return b, fmt.Errorf("identidade duplicada")
			}
			found = &r.Devices[i]
		}
	}
	if found == nil || found.PowerMin == nil || found.PowerMax == nil || found.PowerLimit == nil {
		return b, fmt.Errorf("limites NVIDIA indisponíveis")
	}
	b = control.GPUPowerBounds{DeviceID: id, MinimumWatts: *found.PowerMin, MaximumWatts: *found.PowerMax, CurrentWatts: *found.PowerLimit}
	if err := control.ValidateGPUPowerReduction(b, b.CurrentWatts); err != nil {
		return control.GPUPowerBounds{}, err
	}
	return b, nil
}

// SetPowerWatts is usable only inside this internal package; the transaction
// layer must call it after authorization and durable recovery preparation.
func (d *nvidiaDriver) SetPowerWatts(id string, watts float64) error {
	if math.IsNaN(watts) || math.IsInf(watts, 0) {
		return fmt.Errorf("limite inválido")
	}
	b, err := d.Bounds(id)
	if err != nil {
		return err
	}
	if watts < b.MinimumWatts || watts > b.MaximumWatts {
		return fmt.Errorf("limite fora da faixa reportada")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = d.run(ctx, "-i", id, "-pl", strconv.FormatFloat(watts, 'f', 3, 64)); err != nil {
		return fmt.Errorf("comando NVIDIA falhou: %w", err)
	}
	return ctx.Err()
}
