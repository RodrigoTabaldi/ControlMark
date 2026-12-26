package alerts

import (
	"controlmark/internal/gpu"
	"controlmark/internal/monitoring"
	"controlmark/internal/sensors"
	"fmt"
	"math"
	"sync"
	"time"
)

type Config struct {
	CPU    float64 `json:"cpu"`
	Memory float64 `json:"memory"`
}
type Event struct {
	Timestamp int64   `json:"timestamp"`
	Metric    string  `json:"metric"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	Active    bool    `json:"active"`
}
type metricState struct {
	consecutive int
	active      bool
}
type Engine struct {
	mu            sync.Mutex
	config        Config
	cpu, memory   metricState
	events        []Event
	lastTimestamp int64
	thermal       map[string]*metricState
	lastThermal   int64
	nvidia        map[string]*metricState
	lastNvidia    int64
}

func New() *Engine {
	return &Engine{config: Config{CPU: 90, Memory: 90}, events: []Event{}, thermal: map[string]*metricState{}, nvidia: map[string]*metricState{}}
}
func (e *Engine) Config() Config { e.mu.Lock(); defer e.mu.Unlock(); return e.config }
func (e *Engine) SetConfig(c Config) error {
	if math.IsNaN(c.CPU) || math.IsNaN(c.Memory) || math.IsInf(c.CPU, 0) || math.IsInf(c.Memory, 0) || c.CPU < 10 || c.CPU > 100 || c.Memory < 10 || c.Memory > 100 {
		return fmt.Errorf("limites devem estar entre 10 e 100%%")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.config = c
	e.cpu = metricState{}
	e.memory = metricState{}
	return nil
}
func (e *Engine) Events() []Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]Event{}, e.events...)
}
func (e *Engine) Observe(s monitoring.Snapshot, now time.Time) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if s.Timestamp <= e.lastTimestamp || now.Unix()-s.Timestamp > 10 || s.Timestamp > now.Unix()+1 {
		return
	}
	e.lastTimestamp = s.Timestamp
	e.observe("CPU", s.CPUPercent, e.config.CPU, &e.cpu, s.Timestamp)
	e.observe("RAM", s.MemoryPercent, e.config.Memory, &e.memory, s.Timestamp)
}
func (e *Engine) observe(name string, v *float64, threshold float64, state *metricState, ts int64) {
	if v == nil || math.IsNaN(*v) || math.IsInf(*v, 0) || *v < 0 || *v > 100 {
		state.consecutive = 0
		return
	}
	if !state.active {
		if *v >= threshold {
			state.consecutive++
		} else {
			state.consecutive = 0
		}
		if state.consecutive >= 3 {
			state.active = true
			state.consecutive = 0
			e.add(Event{ts, name, *v, threshold, true})
		}
	} else if *v <= threshold-5 {
		state.active = false
		e.add(Event{ts, name, *v, threshold, false})
	}
}
func (e *Engine) add(v Event) {
	e.events = append(e.events, v)
	if len(e.events) > 100 {
		e.events = append([]Event(nil), e.events[len(e.events)-100:]...)
	}
}

// ObserveThermals reports a conservative user-facing warning, not a manufacturer limit.
// Missing readings reset pending streaks but never clear an active alert.
func (e *Engine) ObserveThermals(result sensors.Result, now time.Time) {
	e.mu.Lock()
	defer e.mu.Unlock()
	ts := now.Unix()
	if ts <= e.lastThermal {
		return
	}
	e.lastThermal = ts
	seen := map[string]bool{}
	if result.Available {
		for _, s := range result.Sensors {
			if s.Type != "Temperature" || s.Identifier == "" || math.IsNaN(s.Value) || math.IsInf(s.Value, 0) || s.Value < -40 || s.Value > 150 {
				continue
			}
			id := s.Identifier
			seen[id] = true
			st := e.thermal[id]
			if st == nil {
				st = &metricState{}
				e.thermal[id] = st
			}
			if !st.active {
				if s.Value >= 85 {
					st.consecutive++
				} else {
					st.consecutive = 0
				}
				if st.consecutive >= 3 {
					st.active = true
					st.consecutive = 0
					e.add(Event{ts, "Temperatura: " + s.Name + " [" + id + "]", s.Value, 85, true})
				}
			} else if s.Value <= 80 {
				st.active = false
				e.add(Event{ts, "Temperatura: " + s.Name + " [" + id + "]", s.Value, 85, false})
			}
		}
	}
	for id, st := range e.thermal {
		if !seen[id] {
			st.consecutive = 0
		}
	}
}

// ObserveNvidia maintains independent alert state for the NVIDIA driver source.
// Missing or failed samples do not clear an active alert.
func (e *Engine) ObserveNvidia(result gpu.Result, now time.Time) {
	e.mu.Lock()
	defer e.mu.Unlock()
	ts := now.Unix()
	if ts <= e.lastNvidia {
		return
	}
	e.lastNvidia = ts
	seen := map[string]bool{}
	if result.Error == "" {
		for _, d := range result.Devices {
			if d.UUID == "" || d.Temperature == nil || math.IsNaN(*d.Temperature) || math.IsInf(*d.Temperature, 0) || *d.Temperature < 0 || *d.Temperature > 150 {
				continue
			}
			id := d.UUID
			if seen[id] {
				continue
			}
			seen[id] = true
			st := e.nvidia[id]
			if st == nil {
				st = &metricState{}
				e.nvidia[id] = st
			}
			v := *d.Temperature
			label := "Temperatura: NVIDIA " + d.Name + " [" + id + "]"
			if !st.active {
				if v >= 85 {
					st.consecutive++
				} else {
					st.consecutive = 0
				}
				if st.consecutive >= 3 {
					st.active = true
					st.consecutive = 0
					e.add(Event{ts, label, v, 85, true})
				}
			} else if v <= 80 {
				st.active = false
				e.add(Event{ts, label, v, 85, false})
			}
		}
	}
	for id, st := range e.nvidia {
		if !seen[id] {
			st.consecutive = 0
		}
	}
}
