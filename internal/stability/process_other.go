//go:build !windows

package stability

import (
	"context"
	"os/exec"
)

type worker struct{ cmd *exec.Cmd }

func startWorker(ctx context.Context, path string, args []string) (*worker, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c := exec.Command(path, args...)
	if err := c.Start(); err != nil {
		return nil, err
	}
	return &worker{c}, nil
}
func (w *worker) Close() {
	if w.cmd.Process != nil {
		_ = w.cmd.Process.Kill()
	}
}
func (w *worker) Wait(ctx context.Context) error {
	done := make(chan error, 1)
	go func() { done <- w.cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		_ = w.cmd.Process.Kill()
		<-done
		return ctx.Err()
	}
}
