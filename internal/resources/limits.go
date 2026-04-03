package resources

import (
	"runtime"
	"runtime/debug"
)

// Apply sets GOMAXPROCS and the soft memory limit according to cfg values.
// A value of 0 means "leave unchanged".
func Apply(gomaxprocs int, memLimitMB int64) {
	if gomaxprocs > 0 {
		runtime.GOMAXPROCS(gomaxprocs)
	}
	if memLimitMB > 0 {
		debug.SetMemoryLimit(memLimitMB * 1024 * 1024)
	}
}
