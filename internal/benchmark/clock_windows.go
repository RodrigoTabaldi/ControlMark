//go:build windows

package benchmark

import (
	"fmt"
	"golang.org/x/sys/windows"
	"unsafe"
)

var perfDLL = windows.NewLazySystemDLL("kernel32.dll")
var perfCounter = perfDLL.NewProc("QueryPerformanceCounter")
var perfFrequency = perfDLL.NewProc("QueryPerformanceFrequency")

func highResolutionNow() (int64, error) {
	var count, freq int64
	ok, _, err := perfFrequency.Call(uintptr(unsafe.Pointer(&freq)))
	if ok == 0 || freq <= 0 {
		return 0, fmt.Errorf("frequência indisponível: %v", err)
	}
	ok, _, err = perfCounter.Call(uintptr(unsafe.Pointer(&count)))
	if ok == 0 || count < 0 {
		return 0, fmt.Errorf("contador indisponível: %v", err)
	}
	return count/freq*1_000_000_000 + (count%freq)*1_000_000_000/freq, nil
}
