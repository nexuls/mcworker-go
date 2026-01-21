package monitor

import (
	"runtime"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

// Metrics holds system resource information
type Metrics struct {
	CPUPercent    float64
	MemoryPercent float64
	MemoryUsedGB  float64
	MemoryTotalGB float64
	NumCPU        int
	Timestamp     time.Time
}

// Monitor handles system metrics collection
type Monitor struct {
	mu       sync.RWMutex
	current  Metrics
	interval time.Duration
	stopChan chan struct{}
	running  bool
}

// NewMonitor creates a new system monitor
func NewMonitor(interval time.Duration) *Monitor {
	return &Monitor{
		interval: interval,
		stopChan: make(chan struct{}),
		current: Metrics{
			NumCPU: runtime.NumCPU(),
		},
	}
}

// Start begins collecting metrics at the configured interval
func (m *Monitor) Start() {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return
	}
	m.running = true
	m.mu.Unlock()

	// Collect initial metrics
	m.collect()

	go func() {
		ticker := time.NewTicker(m.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				m.collect()
			case <-m.stopChan:
				return
			}
		}
	}()
}

// Stop halts metrics collection
func (m *Monitor) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.running {
		close(m.stopChan)
		m.running = false
	}
}

// Get returns the current metrics
func (m *Monitor) Get() Metrics {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.current
}

// collect gathers current system metrics
func (m *Monitor) collect() {
	metrics := Metrics{
		NumCPU:    runtime.NumCPU(),
		Timestamp: time.Now(),
	}

	// CPU usage (average across all cores)
	cpuPercent, err := cpu.Percent(0, false)
	if err == nil && len(cpuPercent) > 0 {
		metrics.CPUPercent = cpuPercent[0]
	}

	// Memory usage
	memInfo, err := mem.VirtualMemory()
	if err == nil {
		metrics.MemoryPercent = memInfo.UsedPercent
		metrics.MemoryUsedGB = float64(memInfo.Used) / (1024 * 1024 * 1024)
		metrics.MemoryTotalGB = float64(memInfo.Total) / (1024 * 1024 * 1024)
	}

	m.mu.Lock()
	m.current = metrics
	m.mu.Unlock()
}
