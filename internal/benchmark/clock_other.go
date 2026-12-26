//go:build !windows

package benchmark

import "time"

func highResolutionNow() (int64, error) { return time.Now().UnixNano(), nil }
