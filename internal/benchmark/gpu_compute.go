package benchmark

import (
	"context"
	"controlmark/internal/gpu"
	"encoding/binary"
	"fmt"
	"github.com/go-mswin/d3d11"
	"github.com/go-mswin/d3d11/d3dcompiler"
	"sort"
	"time"
)

type GPUComputeResult struct {
	Adapter           string  `json:"adapter"`
	VendorID          uint32  `json:"vendorId"`
	Elements          uint32  `json:"elements"`
	Seconds           float64 `json:"seconds"`
	ElementsPerSecond float64 `json:"elementsPerSecond"`
	Method            string  `json:"method"`
	Trials            int     `json:"trials"`
	MinSeconds        float64 `json:"minSeconds"`
	MaxSeconds        float64 `json:"maxSeconds"`
}

const gpuElements = 65536
const gpuTrials = 5
const gpuShader = `cbuffer Params : register(b0) { uint nonce; uint3 padding; };
RWStructuredBuffer<uint> data : register(u0);
[numthreads(64, 1, 1)]
void main(uint3 id : SV_DispatchThreadID) { data[id.x] = id.x * 3 + 7 + nonce; }`

func GPUCompute(ctx context.Context) (GPUComputeResult, error) {
	return GPUComputeForAdapter(ctx, "", 0)
}
func GPUComputeForAdapter(ctx context.Context, expected string, vendorID uint32) (GPUComputeResult, error) {
	return GPUComputeForDevice(ctx, expected, vendorID, "")
}
func GPUComputeForDevice(ctx context.Context, expected string, vendorID uint32, uuid string) (GPUComputeResult, error) {
	var result GPUComputeResult
	if err := ctx.Err(); err != nil {
		return result, err
	}
	code, err := d3dcompiler.Compile([]byte(gpuShader), "controlmark.hlsl", "main", "cs_5_0", 0)
	if err != nil {
		return result, fmt.Errorf("compilação do shader: %w", err)
	}
	device, err := d3d11.CreateDevice(d3d11.Options{})
	if err != nil {
		return result, fmt.Errorf("Direct3D 11: %w", err)
	}
	defer device.Close()
	adapter := device.Adapter()
	if adapter.Software() {
		return result, fmt.Errorf("adaptador gráfico de software não é aceito")
	}
	if expected != "" {
		if adapter.Description != expected || adapter.VendorID != vendorID {
			return result, fmt.Errorf("adaptador Direct3D não corresponde ao dispositivo selecionado")
		}
		single, e := gpu.UniqueNvidia(ctx)
		if e != nil {
			return result, fmt.Errorf("identidade da GPU não confirmada: %w", e)
		}
		if single.Name != expected || vendorID != 0x10de || (uuid != "" && single.UUID != uuid) {
			return result, fmt.Errorf("identidade da GPU não corresponde")
		}
	}
	buffer, err := device.CreateBuffer(d3d11.BufferDesc{Kind: d3d11.KindStructured, Size: gpuElements * 4, Stride: 4, UAV: true})
	if err != nil {
		return result, err
	}
	defer buffer.Close()
	view, err := buffer.UAV()
	if err != nil {
		return result, err
	}
	defer view.Close()
	shader, err := device.CreateComputeShader(code)
	if err != nil {
		return result, err
	}
	defer shader.Close()
	params, err := device.CreateBuffer(d3d11.BufferDesc{Kind: d3d11.KindConstant, Size: 16, Initial: make([]byte, 16)})
	if err != nil {
		return result, err
	}
	defer params.Close()
	c := device.Context()
	defer c.ClearState()
	if err = c.SetShader(shader); err != nil {
		return result, err
	}
	if err = c.SetUAVs(0, view); err != nil {
		return result, err
	}
	if err = c.SetConstantBuffers(0, params); err != nil {
		return result, err
	}
	durations := make([]float64, 0, gpuTrials)
	for trial := uint32(0); trial < gpuTrials; trial++ {
		if err = ctx.Err(); err != nil {
			return result, err
		}
		input := make([]byte, 16)
		binary.LittleEndian.PutUint32(input, trial+1)
		if err = c.UpdateBuffer(params, input); err != nil {
			return result, err
		}
		start, err := highResolutionNow()
		if err != nil {
			return result, err
		}
		if err = c.Dispatch(gpuElements/64, 1, 1); err != nil {
			return result, err
		}
		data, err := c.Readback(buffer, 2*time.Second)
		end, clockErr := highResolutionNow()
		if clockErr != nil {
			return result, clockErr
		}
		elapsed := float64(end-start) / 1e9
		if err != nil {
			return result, fmt.Errorf("execução ou leitura GPU: %w", err)
		}
		if err = ctx.Err(); err != nil {
			return result, err
		}
		if len(data) != gpuElements*4 {
			return result, fmt.Errorf("tamanho de resultado inesperado")
		}
		for i := uint32(0); i < gpuElements; i++ {
			if binary.LittleEndian.Uint32(data[i*4:]) != i*3+7+trial+1 {
				return result, fmt.Errorf("resultado incorreto no elemento %d, execução %d", i, trial+1)
			}
		}
		if elapsed <= 0 {
			return result, fmt.Errorf("resolução de tempo insuficiente")
		}
		durations = append(durations, elapsed)
	}
	sort.Float64s(durations)
	median := durations[len(durations)/2]
	return GPUComputeResult{Adapter: adapter.Description, VendorID: adapter.VendorID, Elements: gpuElements, Seconds: median, ElementsPerSecond: float64(gpuElements) / median, Method: "Direct3D 11 compute v2; mediana de 5 execuções, sincronização e cópia incluídas; não mede FPS", Trials: gpuTrials, MinSeconds: durations[0], MaxSeconds: durations[len(durations)-1]}, nil
}
