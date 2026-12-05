package published

import (
	"sync"
	"time"
)

type DiskReading struct {
	Bytes int64
	At    time.Time
}

type DiskReadings struct {
	mu sync.RWMutex
	m  map[string]DiskReading
}

func NewDiskReadings() *DiskReadings { return &DiskReadings{m: map[string]DiskReading{}} }

func (d *DiskReadings) Set(path string, r DiskReading) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.m[path] = r
}

func (d *DiskReadings) Get(path string) (DiskReading, bool) {
	if d == nil {
		return DiskReading{}, false
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	r, ok := d.m[path]
	return r, ok
}
