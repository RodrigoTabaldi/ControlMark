package diagnostics

import (
	"context"
	"strings"
	"sync"
	"time"
)

type DiskCounter struct {
	Name            string
	PercentDiskTime uint64
}
type DiskCollector struct {
	mu        sync.RWMutex
	value     *float64
	at        time.Time
	delivered time.Time
}

func pickSystemDisk(rows []DiskCounter) *float64 {
	var result *float64
	for _, r := range rows {
		match := false
		for _, x := range strings.Fields(strings.ToUpper(r.Name)) {
			if x == "C:" {
				match = true
			}
		}
		if match {
			if result != nil || r.PercentDiskTime > 10000 {
				return nil
			}
			v := float64(r.PercentDiskTime)
			result = &v
		}
	}
	return result
}
func (d *DiskCollector) Start(ctx context.Context) {
	go func() {
		for {
			v := readDiskCounter()
			d.mu.Lock()
			d.value = v
			d.at = time.Now()
			d.mu.Unlock()
			timer := time.NewTimer(10 * time.Second)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}()
}
func (d *DiskCollector) Snapshot(now time.Time) *float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.value == nil || d.at.IsZero() || now.Before(d.at) || now.Sub(d.at) > 25*time.Second || !d.at.After(d.delivered) {
		return nil
	}
	v := *d.value
	d.delivered = d.at
	return &v
}
