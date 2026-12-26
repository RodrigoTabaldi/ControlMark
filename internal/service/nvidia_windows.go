//go:build windows

package service

import (
	"context"
	"controlmark/internal/gpu"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// newNvidiaDriver is intentionally not connected to UI or any IPC endpoint.
func newNvidiaDriver() *nvidiaDriver {
	return &nvidiaDriver{read: gpu.Read, run: func(ctx context.Context, args ...string) error {
		root := os.Getenv("SystemRoot")
		if root == "" {
			return fmt.Errorf("diretório do Windows indisponível")
		}
		cmd := exec.CommandContext(ctx, filepath.Join(root, "System32", "nvidia-smi.exe"), args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		return cmd.Run()
	}}
}
