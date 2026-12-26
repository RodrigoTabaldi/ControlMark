package benchmark

import (
	"context"
	"fmt"
	"github.com/shirou/gopsutil/v4/mem"
	"time"
)

type CPUResult struct {
	Iterations          uint64  `json:"iterations"`
	Seconds             float64 `json:"seconds"`
	IterationsPerSecond float64 `json:"iterationsPerSecond"`
	Checksum            uint64  `json:"checksum"`
	Method              string  `json:"method"`
}

// Integer workload, fixed length and single goroutine. Results are comparable only within this version and build.
func CPU(ctx context.Context, iterations uint64) (CPUResult, error) {
	if iterations < 1 || iterations > 5000000 {
		return CPUResult{}, fmt.Errorf("número de iterações inválido")
	}
	var x uint64 = 1
	start := time.Now()
	for i := uint64(0); i < iterations; i++ {
		if i%4096 == 0 {
			if err := ctx.Err(); err != nil {
				return CPUResult{}, err
			}
		}
		x = x*1664525 + 1013904223
		x ^= x >> 13
	}
	elapsed := time.Since(start).Seconds()
	if elapsed <= 0 {
		return CPUResult{}, fmt.Errorf("tempo inválido")
	}
	return CPUResult{iterations, elapsed, float64(iterations) / elapsed, x, "v1: uma goroutine, aritmética inteira sequencial; sem aquecimento"}, nil
}

type MemoryResult struct {
	Bytes          int64   `json:"bytes"`
	Passes         int     `json:"passes"`
	Seconds        float64 `json:"seconds"`
	BytesPerSecond float64 `json:"bytesPerSecond"`
	Method         string  `json:"method"`
}

func MemoryCopy(ctx context.Context, size int, passes int) (MemoryResult, error) {
	if size < 1024 || size > 32*1024*1024 || passes < 1 || passes > 4 {
		return MemoryResult{}, fmt.Errorf("parâmetros de memória inválidos")
	}
	v, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return MemoryResult{}, fmt.Errorf("memória disponível desconhecida: %w", err)
	}
	if v.Available < uint64(size)*4+128*1024*1024 {
		return MemoryResult{}, fmt.Errorf("memória disponível insuficiente")
	}
	src := make([]byte, size)
	dst := make([]byte, size)
	for i := range src {
		src[i] = byte(i)
	}
	start := time.Now()
	for i := 0; i < passes; i++ {
		if err := ctx.Err(); err != nil {
			return MemoryResult{}, err
		}
		copy(dst, src)
	}
	elapsed := time.Since(start).Seconds()
	if elapsed <= 0 || dst[size-1] != src[size-1] {
		return MemoryResult{}, fmt.Errorf("falha de verificação")
	}
	return MemoryResult{int64(size) * int64(passes), passes, elapsed, float64(int64(size)*int64(passes)) / elapsed, "v1: cópia sequencial em memória cacheável; não mede latência nem garante acesso à DRAM"}, nil
}
