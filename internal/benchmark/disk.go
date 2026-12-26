package benchmark

import (
	"bytes"
	"context"
	"fmt"
	"github.com/shirou/gopsutil/v4/disk"
	"io"
	"os"
	"path/filepath"
	"time"
)

type DiskResult struct {
	SizeBytes        int64   `json:"sizeBytes"`
	WriteBytesPerSec float64 `json:"writeBytesPerSec"`
	ReadBytesPerSec  float64 `json:"readBytesPerSec"`
	WriteSeconds     float64 `json:"writeSeconds"`
	ReadSeconds      float64 `json:"readSeconds"`
	Path             string  `json:"path"`
	Method           string  `json:"method"`
}

const MaxBytes int64 = 16 * 1024 * 1024

func Sequential(ctx context.Context, dir string, size int64) (result DiskResult, err error) {
	if size < 1024 || size > MaxBytes {
		return result, fmt.Errorf("tamanho deve estar entre 1 KiB e 16 MiB")
	}
	usage, e := disk.UsageWithContext(ctx, dir)
	if e != nil {
		return result, fmt.Errorf("espaço disponível: %w", e)
	}
	if usage.Free < uint64(size*2) {
		return result, fmt.Errorf("espaço livre insuficiente")
	}
	f, e := os.CreateTemp(dir, "controlmark-benchmark-*.tmp")
	if e != nil {
		return result, e
	}
	defer func() {
		closeErr := f.Close()
		removeErr := os.Remove(f.Name())
		if err == nil && closeErr != nil {
			err = closeErr
		}
		if err == nil && removeErr != nil {
			err = removeErr
		}
	}()
	block := make([]byte, 1024*1024)
	for i := range block {
		block[i] = byte((i*31 + 7) % 251)
	}
	start := time.Now()
	for left := size; left > 0; {
		if e = ctx.Err(); e != nil {
			return result, e
		}
		n := int64(len(block))
		if n > left {
			n = left
		}
		if _, e = f.Write(block[:n]); e != nil {
			return result, e
		}
		left -= n
	}
	if e = f.Sync(); e != nil {
		return result, e
	}
	writeSec := time.Since(start).Seconds()
	if _, e = f.Seek(0, io.SeekStart); e != nil {
		return result, e
	}
	buf := make([]byte, len(block))
	start = time.Now()
	for left := size; left > 0; {
		if e = ctx.Err(); e != nil {
			return result, e
		}
		n := int64(len(block))
		if n > left {
			n = left
		}
		if _, e = io.ReadFull(f, buf[:n]); e != nil {
			return result, e
		}
		if !bytes.Equal(buf[:n], block[:n]) {
			return result, fmt.Errorf("falha de verificação dos dados")
		}
		left -= n
	}
	readSec := time.Since(start).Seconds()
	if writeSec <= 0 || readSec <= 0 {
		return result, fmt.Errorf("resolução de tempo insuficiente")
	}
	return DiskResult{size, float64(size) / writeSec, float64(size) / readSec, writeSec, readSec, filepath.Clean(dir), "sequencial 1 MiB; escrita com sync, leitura possivelmente em cache; inclui verificação"}, nil
}
