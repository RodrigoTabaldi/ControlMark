package main

import (
	"context"
	"controlmark/internal/alerts"
	"controlmark/internal/benchmark"
	"controlmark/internal/control"
	"controlmark/internal/diagnostics"
	"controlmark/internal/gpu"
	"controlmark/internal/hardware"
	"controlmark/internal/monitoring"
	"controlmark/internal/sensors"
	"controlmark/internal/storage"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed all:frontend/dist
var assets embed.FS

type App struct {
	collector    *monitoring.Collector
	store        *storage.Store
	ctx          context.Context
	mu           sync.RWMutex
	storageError string
	benchMu      sync.Mutex
	alerts       *alerts.Engine
	diagnosis    *diagnostics.Engine
	diskCounters *diagnostics.DiskCollector
	power        *control.Session
}
type HistoryResult struct {
	Samples []storage.Sample `json:"samples"`
	Error   string           `json:"error"`
}

func (a *App) setError(err error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		a.storageError = err.Error()
	} else {
		a.storageError = ""
	}
}
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.collector.Start(ctx)
	a.diskCounters.Start(ctx)
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				reading := gpu.Read(ctx)
				now := time.Now()
				a.alerts.ObserveNvidia(reading, now)
				a.diagnosis.Observe(now, a.collector.Snapshot(), reading, a.diskCounters.Snapshot(now))
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				a.alerts.ObserveThermals(sensors.Read(), time.Now())
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				a.alerts.Observe(a.collector.Snapshot(), time.Now())
			}
		}
	}()
	dir, err := os.UserConfigDir()
	if err == nil {
		a.store, err = storage.Open(filepath.Join(dir, "ControlMark", "history.db"))
	}
	if err != nil {
		a.setError(err)
		return
	}
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		defer a.store.Close()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s := a.collector.Snapshot()
				if s.Timestamp == 0 {
					continue
				}
				err := a.store.Save(s)
				if err == nil {
					err = a.store.Prune(time.Now().Add(-7 * 24 * time.Hour))
				}
				a.setError(err)
			}
		}
	}()
}
func (a *App) BottleneckSignals() []diagnostics.Finding { return a.diagnosis.Findings(time.Now()) }
func (a *App) AlertEvents() []alerts.Event              { return a.alerts.Events() }
func (a *App) AlertConfig() alerts.Config               { return a.alerts.Config() }
func (a *App) ConfigureAlerts(cpu, memory float64) string {
	if err := a.alerts.SetConfig(alerts.Config{CPU: cpu, Memory: memory}); err != nil {
		return err.Error()
	}
	return "Limites atualizados para esta sessão."
}

// SetFullscreen switches the Wails window between full-screen and windowed mode.
func (a *App) SetFullscreen(enabled bool) {
	if enabled {
		wruntime.WindowFullscreen(a.ctx)
	} else {
		wruntime.WindowUnfullscreen(a.ctx)
	}
}
func (a *App) IsFullscreen() bool            { return wruntime.WindowIsFullscreen(a.ctx) }
func (a *App) Snapshot() monitoring.Snapshot { return a.collector.Snapshot() }
func (a *App) Inventory() hardware.Inventory { return hardware.Discover() }

type StabilityPreflightResult struct {
	GPUDetected      bool     `json:"gpuDetected"`
	GPUName          string   `json:"gpuName"`
	Temperature      *float64 `json:"temperature"`
	ObservationError string   `json:"observationError"`
	GPUEnabled       bool     `json:"gpuEnabled"`
	CPUEnabled       bool     `json:"cpuEnabled"`
	RAMEnabled       bool     `json:"ramEnabled"`
}

// StabilityPreflight is read-only. A valid observation is not an authorization to run a stress test.
func (a *App) StabilityPreflight() StabilityPreflightResult {
	result := StabilityPreflightResult{}
	obs, err := gpu.ObserveUniqueTemperature(a.ctx)
	if err != nil {
		result.ObservationError = err.Error()
		return result
	}
	result.GPUDetected = true
	result.GPUName = obs.UUID
	result.Temperature = &obs.Celsius
	return result
}

type PlanResult struct {
	Plans []control.Plan `json:"plans"`
	Error string         `json:"error"`
}

func (a *App) NvidiaTelemetry() gpu.Result { return gpu.Read(a.ctx) }
func (a *App) Sensors() sensors.Result     { return sensors.Read() }
func (a *App) PowerPlans() PlanResult {
	p, e := control.Plans()
	if e != nil {
		return PlanResult{Error: e.Error()}
	}
	return PlanResult{Plans: p}
}
func (a *App) ActivatePowerPlan(id string) string {
	if a.power == nil {
		return "Registro de recuperação indisponível; alteração bloqueada."
	}
	if err := a.power.Apply(id); err != nil {
		return err.Error()
	}
	return "Plano de energia aplicado."
}

func (a *App) RestorePowerPlan() string {
	if a.power == nil {
		return "Registro de recuperação indisponível."
	}
	if err := a.power.Restore(); err != nil {
		return err.Error()
	}
	return "Plano anterior restaurado."
}

type DiskBenchmarkResult struct {
	Result benchmark.DiskResult `json:"result"`
	Error  string               `json:"error"`
}

func (a *App) RunDiskBenchmark() DiskBenchmarkResult {
	if !a.benchMu.TryLock() {
		return DiskBenchmarkResult{Error: "Já existe um teste em execução"}
	}
	defer a.benchMu.Unlock()
	r, e := benchmark.Sequential(a.ctx, os.TempDir(), benchmark.MaxBytes)
	if e != nil {
		return DiskBenchmarkResult{Error: e.Error()}
	}
	return DiskBenchmarkResult{Result: r}
}

type GPUComputeResult struct {
	Result benchmark.GPUComputeResult `json:"result"`
	Error  string                     `json:"error"`
}

func (a *App) RunGPUComputeBenchmark() GPUComputeResult {
	if !a.benchMu.TryLock() {
		return GPUComputeResult{Error: "Já existe um teste em execução"}
	}
	defer a.benchMu.Unlock()
	r, e := benchmark.GPUCompute(a.ctx)
	if e != nil {
		return GPUComputeResult{Error: e.Error()}
	}
	return GPUComputeResult{Result: r}
}

type CPUResult struct {
	Result benchmark.CPUResult `json:"result"`
	Error  string              `json:"error"`
}
type MemoryResult struct {
	Result benchmark.MemoryResult `json:"result"`
	Error  string                 `json:"error"`
}

func (a *App) RunCPUBenchmark() CPUResult {
	if !a.benchMu.TryLock() {
		return CPUResult{Error: "Já existe um teste em execução"}
	}
	defer a.benchMu.Unlock()
	r, e := benchmark.CPU(a.ctx, 5000000)
	if e != nil {
		return CPUResult{Error: e.Error()}
	}
	return CPUResult{Result: r}
}
func (a *App) RunMemoryBenchmark() MemoryResult {
	if !a.benchMu.TryLock() {
		return MemoryResult{Error: "Já existe um teste em execução"}
	}
	defer a.benchMu.Unlock()
	r, e := benchmark.MemoryCopy(a.ctx, 32*1024*1024, 4)
	if e != nil {
		return MemoryResult{Error: e.Error()}
	}
	return MemoryResult{Result: r}
}
func (a *App) Processes() []monitoring.Process { return a.collector.Processes() }
func (a *App) History() HistoryResult {
	if a.store == nil {
		a.mu.RLock()
		defer a.mu.RUnlock()
		return HistoryResult{Error: a.storageError}
	}
	rows, err := a.store.History(time.Now().Add(-24*time.Hour).Unix(), 10000)
	if err != nil {
		return HistoryResult{Error: err.Error()}
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	return HistoryResult{Samples: rows, Error: a.storageError}
}
func (a *App) ExportHistory(format string) string {
	if format != "csv" && format != "json" {
		return "Formato inválido"
	}
	if a.store == nil {
		return "Histórico indisponível"
	}
	rows, err := a.store.History(time.Now().Add(-7*24*time.Hour).Unix(), 10000)
	if err != nil {
		return err.Error()
	}
	path, err := wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{Title: "Exportar histórico", DefaultFilename: "controlmark-historico." + format, Filters: []wruntime.FileFilter{{DisplayName: format, Pattern: "*." + format}}})
	if err != nil {
		return err.Error()
	}
	if path == "" {
		return "Exportação cancelada"
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Sprintf("Não foi possível criar o arquivo: %v", err)
	}
	err = storage.Export(f, format, rows)
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(path)
		return err.Error()
	}
	return "Histórico exportado com sucesso"
}
func main() {
	app := &App{collector: monitoring.NewCollector(), alerts: alerts.New(), diagnosis: diagnostics.New(), diskCounters: &diagnostics.DiskCollector{}}
	if dir, err := os.UserConfigDir(); err == nil {
		app.power = control.NewPersistentSession(control.SystemPower{}, filepath.Join(dir, "ControlMark", "power-restore.txt"))
	}
	err := wails.Run(&options.App{Title: "ControlMark", Fullscreen: true, Width: 1440, Height: 900, MinWidth: 1000, MinHeight: 680, BackgroundColour: &options.RGBA{R: 11, G: 15, B: 22, A: 255}, AssetServer: &assetserver.Options{Assets: assets}, OnStartup: app.startup, Bind: []interface{}{app}})
	if err != nil {
		println("ControlMark:", err.Error())
	}
}
