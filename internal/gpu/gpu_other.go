//go:build !windows

package gpu

import "context"

func Read(ctx context.Context) Result {
	return Result{Devices: []Device{}, Error: "Telemetria NVIDIA não disponível nesta plataforma"}
}
