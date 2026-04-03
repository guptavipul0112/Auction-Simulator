package obs

import (
	"fmt"
	"os"
	"runtime/pprof"
)

// CPUProfiler manages an optional CPU profile file.
type CPUProfiler struct {
	f *os.File
}

// StartCPUProfile opens path for writing and begins CPU profiling.
// Returns a no-op profiler when path is empty.
func StartCPUProfile(path string) (*CPUProfiler, error) {
	if path == "" {
		return &CPUProfiler{}, nil
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("creating cpu profile file %q: %w", path, err)
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		f.Close()
		return nil, fmt.Errorf("starting cpu profile: %w", err)
	}
	return &CPUProfiler{f: f}, nil
}

// Stop ends CPU profiling and closes the profile file.
func (p *CPUProfiler) Stop() {
	if p.f == nil {
		return
	}
	pprof.StopCPUProfile()
	p.f.Close()
	p.f = nil
}
