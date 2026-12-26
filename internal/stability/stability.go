package stability

import (
	"context"
	"controlmark/internal/thermal"
	"fmt"
	"runtime"
	"strconv"
	"time"
)

type CPUConfig struct {
	SensorID string
	LimitC   float64
	Duration time.Duration
	Threads  int
}

// RunCPU is an internal prototype. A production source must prove sensor identity,
// acquisition freshness and cancellation before this may be exposed to users.
func RunCPU(ctx context.Context, source thermal.Source, workerPath string, c CPUConfig) error {
	return runGuarded(ctx, source, workerPath, c, "cpu", nil)
}

// RunRAM exercises a fixed 16 MiB buffer; production sensor integration is not yet available.
func RunRAM(ctx context.Context, source thermal.Source, workerPath string, c CPUConfig) error {
	if c.Threads != 1 {
		return fmt.Errorf("RAM requer uma thread")
	}
	return runGuarded(ctx, source, workerPath, c, "ram", nil)
}

type GPUConfig struct {
	SensorID string
	LimitC   float64
	Duration time.Duration
	Adapter  string
	VendorID uint32
}

// RunGPU is experimental; callers must establish an unambiguous sensor-adapter mapping.
func RunGPU(ctx context.Context, source thermal.Source, workerPath string, c GPUConfig) error {
	if c.Adapter == "" || c.VendorID == 0 || c.VendorID > 65535 || c.Duration > 5*time.Second || c.LimitC > 80 {
		return fmt.Errorf("configuração GPU inválida")
	}
	args := []string{"-adapter", c.Adapter, "-vendor", strconv.FormatUint(uint64(c.VendorID), 10), "-gpu-id", c.SensorID}
	return runGuarded(ctx, source, workerPath, CPUConfig{c.SensorID, c.LimitC, c.Duration, 1}, "gpu", args)
}
func runGuarded(ctx context.Context, source thermal.Source, workerPath string, c CPUConfig, mode string, extra []string) error {
	maxThreads := runtime.NumCPU() / 2
	if maxThreads < 1 {
		maxThreads = 1
	}
	if maxThreads > 2 {
		maxThreads = 2
	}
	if source == nil || workerPath == "" || c.SensorID == "" || c.LimitC < 40 || c.LimitC > 85 || c.Duration < 100*time.Millisecond || c.Duration > 30*time.Second || c.Threads < 1 || c.Threads > maxThreads {
		return fmt.Errorf("configuração de estabilidade inválida")
	}
	guard, err := thermal.NewGuard(map[string]float64{c.SensorID: c.LimitC}, 3*time.Second)
	if err != nil {
		return err
	}
	runner := thermal.Runner{Guard: guard, Source: source, Interval: 500 * time.Millisecond, ReadTimeout: time.Second, StopTimeout: 3 * time.Second, Duration: c.Duration + 2*time.Second}
	return runner.Run(ctx, func(runCtx context.Context) error {
		args := []string{"-mode", mode, "-duration", c.Duration.String(), "-threads", strconv.Itoa(c.Threads)}
		args = append(args, extra...)
		if err := runCtx.Err(); err != nil {
			return err
		}
		w, err := startWorker(runCtx, workerPath, args)
		if err != nil {
			return fmt.Errorf("iniciar carga isolada: %w", err)
		}
		defer w.Close()
		if err = w.Wait(runCtx); err != nil {
			return fmt.Errorf("carga isolada: %w", err)
		}
		return nil
	})
}
