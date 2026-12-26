//go:build windows

package gpu

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

func Read(ctx context.Context) Result {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	root := os.Getenv("SystemRoot")
	if root == "" {
		return Result{Devices: []Device{}, Error: "Diretório do sistema indisponível"}
	}
	cmd := exec.CommandContext(ctx, filepath.Join(root, "System32", "nvidia-smi.exe"), "--query-gpu=uuid,name,temperature.gpu,utilization.gpu,clocks.current.graphics,memory.used,memory.total,power.draw,power.limit,power.min_limit,power.max_limit", "--format=csv,noheader,nounits")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, e := cmd.Output()
	if e != nil {
		return Result{Devices: []Device{}, Error: fmt.Sprintf("Telemetria NVIDIA indisponível: %v", e)}
	}
	devices, e := parse(string(out))
	if e != nil {
		return Result{Devices: []Device{}, Error: fmt.Sprintf("Resposta NVIDIA inválida: %v", e)}
	}
	return Result{Devices: devices}
}
