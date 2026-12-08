//go:build !linux && !darwin && !freebsd && !netbsd && !openbsd && !windows

package uptime

import (
	"fmt"
	"runtime"
	"time"
)

func get() (time.Duration, error) {
	return 0, fmt.Errorf("uptime statistics not implemented for: %s", runtime.GOOS)
}
