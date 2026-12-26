package monitoring

import (
	"context"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
	"github.com/shirou/gopsutil/v4/process"
)

type Snapshot struct {
	Timestamp           int64    `json:"timestamp"`
	CPUName             string   `json:"cpuName"`
	CPUPercent          *float64 `json:"cpuPercent"`
	Cores               int      `json:"cores"`
	Threads             int      `json:"threads"`
	MemoryTotal         uint64   `json:"memoryTotal"`
	MemoryUsed          uint64   `json:"memoryUsed"`
	MemoryPercent       *float64 `json:"memoryPercent"`
	DiskTotal           uint64   `json:"diskTotal"`
	DiskUsed            uint64   `json:"diskUsed"`
	DiskPercent         *float64 `json:"diskPercent"`
	ReadBytesPerSec     *float64 `json:"readBytesPerSec"`
	WriteBytesPerSec    *float64 `json:"writeBytesPerSec"`
	DownloadBytesPerSec *float64 `json:"downloadBytesPerSec"`
	UploadBytesPerSec   *float64 `json:"uploadBytesPerSec"`
	Hostname            string   `json:"hostname"`
	OS                  string   `json:"os"`
	Uptime              uint64   `json:"uptime"`
	Errors              []string `json:"errors"`
}
type Process struct {
	PID     int32  `json:"pid"`
	Name    string `json:"name"`
	Memory  uint64 `json:"memory"`
	Threads int32  `json:"threads"`
}
type Collector struct {
	mu      sync.RWMutex
	current Snapshot
}

func NewCollector() *Collector { return &Collector{} }
func (c *Collector) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s := c.current
	s.Errors = append([]string(nil), s.Errors...)
	return s
}
func ptr(v float64) *float64 { return &v }
func rate(now, previous uint64, elapsed float64) *float64 {
	if elapsed <= 0 || now < previous {
		return nil
	}
	return ptr(float64(now-previous) / elapsed)
}
func (c *Collector) Start(ctx context.Context) { go c.run(ctx) }
func (c *Collector) run(ctx context.Context) {
	var lastDisk disk.IOCountersStat
	var lastNet net.IOCountersStat
	var lastDiskTime, lastNetTime time.Time
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		s := Snapshot{Timestamp: time.Now().Unix(), Threads: runtime.NumCPU(), Errors: []string{}}
		if info, e := cpu.InfoWithContext(ctx); e == nil && len(info) > 0 {
			s.CPUName = info[0].ModelName
		} else {
			s.Errors = append(s.Errors, "Identificação da CPU indisponível")
		}
		if n, e := cpu.CountsWithContext(ctx, false); e == nil {
			s.Cores = n
		}
		if v, e := cpu.PercentWithContext(ctx, 0, false); e == nil && len(v) > 0 {
			s.CPUPercent = ptr(v[0])
		} else {
			s.Errors = append(s.Errors, "Uso da CPU indisponível")
		}
		if v, e := mem.VirtualMemoryWithContext(ctx); e == nil {
			s.MemoryTotal = v.Total
			s.MemoryUsed = v.Used
			s.MemoryPercent = ptr(v.UsedPercent)
		} else {
			s.Errors = append(s.Errors, "Memória indisponível")
		}
		if v, e := disk.UsageWithContext(ctx, "C:\\"); e == nil {
			s.DiskTotal = v.Total
			s.DiskUsed = v.Used
			s.DiskPercent = ptr(v.UsedPercent)
		} else {
			s.Errors = append(s.Errors, "Unidade do sistema indisponível")
		}
		if v, e := host.InfoWithContext(ctx); e == nil {
			s.Hostname = v.Hostname
			s.OS = v.Platform + " " + v.PlatformVersion
			s.Uptime = v.Uptime
		}
		now := time.Now()

		if v, e := disk.IOCountersWithContext(ctx); e == nil {
			var d disk.IOCountersStat
			for _, x := range v {
				d.ReadBytes += x.ReadBytes
				d.WriteBytes += x.WriteBytes
			}
			if !lastDiskTime.IsZero() {
				s.ReadBytesPerSec = rate(d.ReadBytes, lastDisk.ReadBytes, now.Sub(lastDiskTime).Seconds())
				s.WriteBytesPerSec = rate(d.WriteBytes, lastDisk.WriteBytes, now.Sub(lastDiskTime).Seconds())
			}
			lastDisk = d
			lastDiskTime = now
		}
		if v, e := net.IOCountersWithContext(ctx, false); e == nil && len(v) > 0 {
			n := v[0]
			if !lastNetTime.IsZero() {
				s.DownloadBytesPerSec = rate(n.BytesRecv, lastNet.BytesRecv, now.Sub(lastNetTime).Seconds())
				s.UploadBytesPerSec = rate(n.BytesSent, lastNet.BytesSent, now.Sub(lastNetTime).Seconds())
			}
			lastNet = n
			lastNetTime = now
		}
		c.mu.Lock()
		c.current = s
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
func (c *Collector) Processes() []Process {
	ps, e := process.Processes()
	if e != nil {
		return []Process{}
	}
	out := make([]Process, 0, len(ps))
	for _, p := range ps {
		name, e := p.Name()
		if e != nil {
			continue
		}
		m, _ := p.MemoryInfo()
		threads, _ := p.NumThreads()
		item := Process{PID: p.Pid, Name: name, Threads: threads}
		if m != nil {
			item.Memory = m.RSS
		}
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Memory > out[j].Memory })
	if len(out) > 50 {
		out = out[:50]
	}
	return out
}
