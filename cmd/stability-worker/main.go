package main

import (
	"context"
	"controlmark/internal/benchmark"
	"flag"
	"fmt"
	"github.com/shirou/gopsutil/v4/mem"
	"os"
	"runtime"
	"sync"
	"time"
)

func run(ctx context.Context, threads int) {
	var wg sync.WaitGroup
	for i := 0; i < threads; i++ {
		wg.Add(1)
		go func(seed uint64) {
			defer wg.Done()
			x := seed + 1
			for {
				select {
				case <-ctx.Done():
					return
				default:
				}
				until := time.Now().Add(10 * time.Millisecond)
				for time.Now().Before(until) {
					for n := 0; n < 4096; n++ {
						x = x*1664525 + 1013904223
					}
					if ctx.Err() != nil {
						return
					}
				}
				timer := time.NewTimer(90 * time.Millisecond)
				select {
				case <-ctx.Done():
					timer.Stop()
					runtime.KeepAlive(x)
					return
				case <-timer.C:
				}
			}
		}(uint64(i))
	}
	wg.Wait()
}
func runMemory(ctx context.Context) error {
	const size = 16 * 1024 * 1024
	info, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return fmt.Errorf("memória disponível indisponível: %w", err)
	}
	if info.Available < 256*1024*1024+size {
		return fmt.Errorf("memória disponível insuficiente")
	}
	data := make([]byte, size)
	var cycle byte
	completed := false
	finish := func() error {
		runtime.KeepAlive(data)
		if !completed {
			return fmt.Errorf("nenhuma verificação completa de memória")
		}
		return nil
	}
	for {
		for start := 0; start < len(data); start += 65536 {
			if ctx.Err() != nil {
				return finish()
			}
			end := start + 65536
			if end > len(data) {
				end = len(data)
			}
			for i := start; i < end; i++ {
				data[i] = byte(i) + cycle
			}
		}
		for start := 0; start < len(data); start += 65536 {
			if ctx.Err() != nil {
				return finish()
			}
			end := start + 65536
			if end > len(data) {
				end = len(data)
			}
			for i := start; i < end; i++ {
				if data[i] != byte(i)+cycle {
					return fmt.Errorf("falha de verificação de memória")
				}
			}
		}
		completed = true
		cycle++
		timer := time.NewTimer(90 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return finish()
		case <-timer.C:
		}
	}
}
func runGPU(ctx context.Context, adapter string, vendor uint32, uuid string) error {
	completed := false
	for {
		if ctx.Err() != nil {
			if !completed {
				return fmt.Errorf("nenhuma execução de GPU concluída")
			}
			return nil
		}
		_, err := benchmark.GPUComputeForDevice(ctx, adapter, vendor, uuid)
		if err != nil {
			if ctx.Err() != nil && completed {
				return nil
			}
			return err
		}
		completed = true
		timer := time.NewTimer(250 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
}
func main() {
	mode := flag.String("mode", "cpu", "bounded workload")
	adapter := flag.String("adapter", "", "expected adapter name")
	vendor := flag.Uint("vendor", 0, "expected vendor ID")
	gpuID := flag.String("gpu-id", "", "expected NVIDIA UUID")
	duration := flag.Duration("duration", 0, "maximum duration")
	threads := flag.Int("threads", 1, "number of workers")
	flag.Parse()
	maxThreads := runtime.NumCPU() / 2
	if maxThreads < 1 {
		maxThreads = 1
	}
	if maxThreads > 2 {
		maxThreads = 2
	}
	if (*mode != "cpu" && *mode != "ram" && *mode != "gpu") || (*mode == "gpu" && (*adapter == "" || *gpuID == "" || *vendor == 0 || *vendor > 65535 || *threads != 1 || *duration > 5*time.Second)) || (*mode == "ram" && *threads != 1) || *duration < 100*time.Millisecond || *duration > 30*time.Second || *threads < 1 || *threads > maxThreads {
		fmt.Fprintln(os.Stderr, "invalid bounded workload parameters")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()
	if *mode == "ram" {
		if err := runMemory(ctx); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else if *mode == "gpu" {
		if err := runGPU(ctx, *adapter, uint32(*vendor), *gpuID); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	} else {
		run(ctx, *threads)
	}
}
