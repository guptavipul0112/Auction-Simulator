package obs

import (
	"fmt"
	"os"
	"runtime/trace"
)

// Tracer manages an optional execution trace file.
type Tracer struct {
	f *os.File
}

// StartTrace opens path for writing and begins execution tracing.
// Returns a no-op tracer when path is empty.
func StartTrace(path string) (*Tracer, error) {
	if path == "" {
		return &Tracer{}, nil
	}
	f, err := os.Create(path)
	if err != nil {
		return nil, fmt.Errorf("creating trace file %q: %w", path, err)
	}
	if err := trace.Start(f); err != nil {
		f.Close()
		return nil, fmt.Errorf("starting trace: %w", err)
	}
	return &Tracer{f: f}, nil
}

// Stop ends execution tracing and closes the trace file.
func (t *Tracer) Stop() {
	if t.f == nil {
		return
	}
	trace.Stop()
	t.f.Close()
	t.f = nil
}
