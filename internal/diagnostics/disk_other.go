//go:build !windows

package diagnostics

func readDiskCounter() *float64 { return nil }
