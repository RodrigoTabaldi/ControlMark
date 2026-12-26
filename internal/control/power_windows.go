//go:build windows

package control

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func command(args ...string) *exec.Cmd {
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "powercfg.exe"), args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}
func Plans() ([]Plan, error) {
	out, err := command("/list").Output()
	if err != nil {
		return nil, fmt.Errorf("não foi possível consultar planos: %w", err)
	}
	p := parsePlans(string(out))
	if len(p) == 0 {
		return nil, fmt.Errorf("nenhum plano de energia foi encontrado")
	}
	return p, nil
}
func Activate(id string) error {
	if err := validate(id); err != nil {
		return err
	}
	plans, err := Plans()
	if err != nil {
		return err
	}
	for _, p := range plans {
		if p.ID == id {
			if err := command("/setactive", id).Run(); err != nil {
				return fmt.Errorf("não foi possível aplicar o plano: %w", err)
			}
			return nil
		}
	}
	return fmt.Errorf("plano não encontrado")
}
