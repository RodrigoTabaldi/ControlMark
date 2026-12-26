package control

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sync"
)

// GPUDriver is an abstraction for a future authenticated privileged service.
// No implementation that writes hardware is shipped by this package.
type GPUDriver interface {
	Bounds(deviceID string) (GPUPowerBounds, error)
	SetPowerWatts(deviceID string, watts float64) error
}
type gpuRecovery struct {
	Version        int     `json:"version"`
	DeviceID       string  `json:"deviceId"`
	OriginalWatts  float64 `json:"originalWatts"`
	RequestedWatts float64 `json:"requestedWatts"`
}
type GPUTransaction struct {
	mu     sync.Mutex
	driver GPUDriver
	path   string
}

func NewGPUTransaction(driver GPUDriver, journalPath string) *GPUTransaction {
	return &GPUTransaction{driver: driver, path: journalPath}
}
func (t *GPUTransaction) save(j gpuRecovery) error {
	if t.path == "" {
		return fmt.Errorf("caminho de recuperação indisponível")
	}
	if err := os.MkdirAll(filepath.Dir(t.path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(j)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(t.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("registro pendente ou indisponível: %w", err)
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(t.path)
		return fmt.Errorf("registro de recuperação: %w", err)
	}
	return nil
}
func (t *GPUTransaction) load() (gpuRecovery, error) {
	var j gpuRecovery
	f, err := os.Open(t.path)
	if err != nil {
		return j, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil {
		return j, err
	}
	if len(b) > 4096 {
		return j, fmt.Errorf("registro de recuperação inválido")
	}
	if err = json.Unmarshal(b, &j); err != nil {
		return j, err
	}
	if j.Version != 1 || j.DeviceID == "" || math.IsNaN(j.OriginalWatts) || math.IsInf(j.OriginalWatts, 0) || j.OriginalWatts <= 0 || math.IsNaN(j.RequestedWatts) || math.IsInf(j.RequestedWatts, 0) || j.RequestedWatts <= 0 {
		return j, fmt.Errorf("registro de recuperação inválido")
	}
	return j, nil
}
func sameWatts(a, b float64) bool { return math.Abs(a-b) < 0.01 }

// Reduce retains the journal on all ambiguous or failed driver operations.
func (t *GPUTransaction) Reduce(id string, watts float64) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.driver == nil || t.path == "" {
		return fmt.Errorf("serviço ou registro indisponível")
	}
	b, err := t.driver.Bounds(id)
	if err != nil {
		return err
	}
	if b.DeviceID != id {
		return fmt.Errorf("identidade da GPU não corresponde")
	}
	if err = ValidateGPUPowerReduction(b, watts); err != nil {
		return err
	}
	if err = t.save(gpuRecovery{1, id, b.CurrentWatts, watts}); err != nil {
		return err
	}
	if err = t.driver.SetPowerWatts(id, watts); err != nil {
		return fmt.Errorf("alteração incerta; restauração necessária: %w", err)
	}
	after, err := t.driver.Bounds(id)
	if err != nil || after.DeviceID != id || !sameWatts(after.CurrentWatts, watts) {
		return fmt.Errorf("alteração não confirmada; restauração necessária")
	}
	return nil
}

// Restore removes the journal only after the driver confirms the original value.
func (t *GPUTransaction) Restore() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.driver == nil || t.path == "" {
		return fmt.Errorf("serviço ou registro indisponível")
	}
	j, err := t.load()
	if err != nil {
		return err
	}
	b, err := t.driver.Bounds(j.DeviceID)
	if err != nil {
		return err
	}
	if b.DeviceID != j.DeviceID || math.IsNaN(b.MinimumWatts) || math.IsNaN(b.MaximumWatts) || math.IsInf(b.MinimumWatts, 0) || math.IsInf(b.MaximumWatts, 0) || b.MinimumWatts <= 0 || b.MaximumWatts < b.MinimumWatts || j.OriginalWatts < b.MinimumWatts || j.OriginalWatts > b.MaximumWatts {
		return fmt.Errorf("dispositivo ou faixa de recuperação inválidos")
	}
	if err = t.driver.SetPowerWatts(j.DeviceID, j.OriginalWatts); err != nil {
		return fmt.Errorf("restauração incerta: %w", err)
	}
	after, err := t.driver.Bounds(j.DeviceID)
	if err != nil || after.DeviceID != j.DeviceID || !sameWatts(after.CurrentWatts, j.OriginalWatts) {
		return fmt.Errorf("restauração não confirmada")
	}
	if err = os.Remove(t.path); err != nil {
		return fmt.Errorf("restauração confirmada, mas registro não removido: %w", err)
	}
	return nil
}
