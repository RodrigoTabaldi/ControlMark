package diagnostics

import (
	"controlmark/internal/gpu"
	"controlmark/internal/monitoring"
	"math"
	"sync"
	"time"
)

type Finding struct {
	Component string `json:"component"`
	State     string `json:"state"`
	Detail    string `json:"detail"`
}
type sample struct {
	cpu, ram, disk *float64
	gpus           map[string]*float64
}
type Engine struct {
	mu                  sync.Mutex
	history             []sample
	last                time.Time
	lastSystemTimestamp int64
	names               map[string]string
}

func New() *Engine { return &Engine{names: map[string]string{}} }
func valid(v *float64) *float64 {
	if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0 || *v > 100 {
		return nil
	}
	x := *v
	return &x
}
func (e *Engine) Observe(now time.Time, s monitoring.Snapshot, g gpu.Result, disk *float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.last.IsZero() && (now.Before(e.last) || now.Sub(e.last) > 25*time.Second) {
		e.history = nil
		e.last = time.Time{}
		e.lastSystemTimestamp = 0
		e.names = map[string]string{}
	}
	if !e.last.IsZero() && now.Sub(e.last) < 5*time.Second {
		return
	}
	e.last = now
	v := sample{gpus: map[string]*float64{}}
	if disk != nil && !math.IsNaN(*disk) && !math.IsInf(*disk, 0) && *disk >= 0 && *disk <= 10000 {
		x := *disk
		v.disk = &x
	}
	if s.Timestamp > e.lastSystemTimestamp && now.Unix()-s.Timestamp <= 10 && s.Timestamp <= now.Unix()+1 {
		e.lastSystemTimestamp = s.Timestamp
		v.cpu = valid(s.CPUPercent)
		v.ram = valid(s.MemoryPercent)
	}
	if g.Error == "" {
		for _, d := range g.Devices {
			if d.UUID != "" {
				v.gpus[d.UUID] = valid(d.Utilization)
				e.names[d.UUID] = d.Name
			}
		}
	}
	e.history = append(e.history, v)
	if len(e.history) > 6 {
		e.history = e.history[len(e.history)-6:]
	}
}
func classify(component string, vals []*float64) Finding {
	n, high := 0, 0
	for _, v := range vals {
		if v != nil {
			n++
			if *v >= 90 {
				high++
			}
		}
	}
	if n < 6 {
		return Finding{component, "dados insuficientes", "São necessárias seis amostras válidas recentes."}
	}
	if high >= 4 {
		return Finding{component, "possível limitação", "Utilização de pelo menos 90% em quatro ou mais das últimas seis amostras. Verifique a carga e outras métricas; não é diagnóstico conclusivo."}
	}
	return Finding{component, "sem sinal sustentado", "O limiar de utilização não foi atingido em quatro das últimas seis amostras; isso não descarta gargalo."}
}
func (e *Engine) Findings(now time.Time) []Finding {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := []Finding{}
	var cpu, ram, disk []*float64
	gpuVals := map[string][]*float64{}
	for id := range e.names {
		gpuVals[id] = nil
	}
	if !e.last.IsZero() && now.Sub(e.last) <= 25*time.Second && !now.Before(e.last) {
		for _, s := range e.history {
			cpu = append(cpu, s.cpu)
			ram = append(ram, s.ram)
			disk = append(disk, s.disk)
			for id := range gpuVals {
				gpuVals[id] = append(gpuVals[id], s.gpus[id])
			}
		}
	}
	out = append(out, classify("CPU", cpu), classify("RAM", ram))
	if len(gpuVals) == 0 {
		out = append(out, Finding{"GPU", "dados insuficientes", "Utilização de GPU indisponível; requer telemetria compatível."})
	} else {
		for id, v := range gpuVals {
			out = append(out, classify("GPU · "+e.names[id]+" · "+id, v))
		}
	}
	df := classify("Armazenamento · disco de C:", disk)
	if df.State == "possível limitação" {
		df.Detail = "PercentDiskTime do disco físico que contém C: ficou em pelo menos 90% em quatro das últimas seis amostras. Operações simultâneas podem elevar o contador acima de 100%; alta atividade não comprova gargalo."
	} else if df.State == "dados insuficientes" {
		df.Detail = "Contador físico do disco de C: indisponível, ambíguo ou com menos de seis amostras válidas."
	} else {
		df.Detail = "Não houve atividade sustentada acima do limiar; isso não descarta latência ou gargalo em outro disco."
	}
	out = append(out, df)
	return out
}
