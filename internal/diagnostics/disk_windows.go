//go:build windows

package diagnostics

import "github.com/yusufpapurcu/wmi"

func readDiskCounter() *float64 {
	var rows []DiskCounter
	if err := wmi.Query("SELECT Name, PercentDiskTime FROM Win32_PerfFormattedData_PerfDisk_PhysicalDisk", &rows); err != nil {
		return nil
	}
	return pickSystemDisk(rows)
}
