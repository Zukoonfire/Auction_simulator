package metrics

import (
	"auction-simulator/internal/config"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"
)

// ResourceMonitor tracks and standardizes CPU and memory usage
type ResourceMonitor struct {
	// Configuration
	maxCPUPercent   float64
	maxMemoryMB     float64
	monitorInterval time.Duration

	// Monitoring data
	cpuSamples    []float64
	memorySamples []float64
	timestamps    []time.Time

	// Control
	isMonitoring bool
	stopChan     chan bool
	mutex        sync.RWMutex

	// Statistics
	startStats      runtime.MemStats
	endStats        runtime.MemStats
	peakMemoryUsage uint64
	avgCPUUsage     float64
}

// NewResourceMonitor creates a new resource monitor with standardized limits
func NewResourceMonitor() *ResourceMonitor {
	return &ResourceMonitor{
		maxCPUPercent:   config.MaxCPUUsage,
		maxMemoryMB:     config.MaxMemoryUsage,
		monitorInterval: 100 * time.Millisecond,
		cpuSamples:      make([]float64, 0),
		memorySamples:   make([]float64, 0),
		timestamps:      make([]time.Time, 0),
		stopChan:        make(chan bool, 1),
	}
}

// NewResourceMonitorWithLimits creates a monitor with custom resource limits
func NewResourceMonitorWithLimits(maxCPUPercent, maxMemoryMB float64) *ResourceMonitor {
	rm := NewResourceMonitor()
	rm.maxCPUPercent = maxCPUPercent
	rm.maxMemoryMB = maxMemoryMB
	return rm
}

// StartMonitoring begins resource monitoring
func (rm *ResourceMonitor) StartMonitoring() {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if rm.isMonitoring {
		return
	}

	rm.isMonitoring = true
	runtime.ReadMemStats(&rm.startStats)

	fmt.Printf("🖥️  Resource monitoring started (CPU: %.1f%%, Memory: %.0f MB)\n",
		rm.maxCPUPercent, rm.maxMemoryMB)

	go rm.monitoringLoop()
}

// StopMonitoring stops resource monitoring
func (rm *ResourceMonitor) StopMonitoring() {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()

	if !rm.isMonitoring {
		return
	}

	rm.isMonitoring = false
	runtime.ReadMemStats(&rm.endStats)

	// Signal monitoring loop to stop
	select {
	case rm.stopChan <- true:
	default:
	}

	// Calculate statistics without additional locking (we already have the lock)
	rm.calculateStatisticsUnsafe()
	fmt.Println("🖥️  Resource monitoring stopped")
}

// monitoringLoop continuously monitors resource usage
func (rm *ResourceMonitor) monitoringLoop() {
	ticker := time.NewTicker(rm.monitorInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rm.collectSample()
		case <-rm.stopChan:
			return
		}
	}
}

// collectSample collects a single resource usage sample
func (rm *ResourceMonitor) collectSample() {
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// Memory usage in MB
	memoryMB := float64(memStats.Alloc) / 1024 / 1024

	// CPU usage approximation (simplified for this simulation)
	// In a real application, you would use more sophisticated CPU monitoring
	cpuPercent := rm.estimateCPUUsage()

	rm.mutex.Lock()
	rm.cpuSamples = append(rm.cpuSamples, cpuPercent)
	rm.memorySamples = append(rm.memorySamples, memoryMB)
	rm.timestamps = append(rm.timestamps, time.Now())

	// Track peak memory usage
	if memStats.Alloc > rm.peakMemoryUsage {
		rm.peakMemoryUsage = memStats.Alloc
	}
	rm.mutex.Unlock()

	// Check if we're exceeding limits
	rm.checkResourceLimits(cpuPercent, memoryMB)
}

// estimateCPUUsage provides a simplified CPU usage estimation
func (rm *ResourceMonitor) estimateCPUUsage() float64 {
	// This is a simplified estimation based on goroutines
	// In production, you'd use more sophisticated methods
	numGoroutines := float64(runtime.NumGoroutine())
	numCPU := float64(runtime.NumCPU())

	// Estimate based on goroutine activity relative to available CPUs
	estimate := (numGoroutines / numCPU) * 10 // Simplified calculation

	if estimate > 100 {
		estimate = 100
	}

	return estimate
}

// checkResourceLimits monitors for resource limit violations
func (rm *ResourceMonitor) checkResourceLimits(cpuPercent, memoryMB float64) {
	if cpuPercent > rm.maxCPUPercent {
		fmt.Printf("⚠️  CPU usage warning: %.1f%% (limit: %.1f%%)\n", cpuPercent, rm.maxCPUPercent)
	}

	if memoryMB > rm.maxMemoryMB {
		fmt.Printf("⚠️  Memory usage warning: %.1f MB (limit: %.1f MB)\n", memoryMB, rm.maxMemoryMB)
	}
}

// calculateStatistics computes average and peak resource usage
func (rm *ResourceMonitor) calculateStatistics() {
	rm.mutex.Lock()
	defer rm.mutex.Unlock()
	rm.calculateStatisticsUnsafe()
}

// calculateStatisticsUnsafe computes statistics without acquiring the mutex (internal use)
func (rm *ResourceMonitor) calculateStatisticsUnsafe() {
	if len(rm.cpuSamples) == 0 {
		return
	}

	// Calculate average CPU usage
	var totalCPU float64
	for _, cpu := range rm.cpuSamples {
		totalCPU += cpu
	}
	rm.avgCPUUsage = totalCPU / float64(len(rm.cpuSamples))
}

// GetResourceReport generates a comprehensive resource usage report
func (rm *ResourceMonitor) GetResourceReport() *ResourceReport {
	rm.mutex.RLock()
	defer rm.mutex.RUnlock()

	var peakMemoryMB float64
	var avgMemoryMB float64
	var maxCPU float64

	if len(rm.memorySamples) > 0 {
		var totalMemory float64
		for _, mem := range rm.memorySamples {
			totalMemory += mem
			if mem > peakMemoryMB {
				peakMemoryMB = mem
			}
		}
		avgMemoryMB = totalMemory / float64(len(rm.memorySamples))
	}

	if len(rm.cpuSamples) > 0 {
		for _, cpu := range rm.cpuSamples {
			if cpu > maxCPU {
				maxCPU = cpu
			}
		}
	}

	return &ResourceReport{
		MaxCPUPercent:   rm.maxCPUPercent,
		MaxMemoryMB:     rm.maxMemoryMB,
		AvgCPUUsage:     rm.avgCPUUsage,
		MaxCPUUsage:     maxCPU,
		AvgMemoryUsage:  avgMemoryMB,
		PeakMemoryUsage: peakMemoryMB,
		SampleCount:     len(rm.cpuSamples),
		MonitorDuration: rm.getMonitoringDuration(),
		StartMemStats:   rm.startStats,
		EndMemStats:     rm.endStats,
		NumGoroutines:   runtime.NumGoroutine(),
		NumCPU:          runtime.NumCPU(),
		GoVersion:       runtime.Version(),
	}
}

// getMonitoringDuration calculates total monitoring duration
func (rm *ResourceMonitor) getMonitoringDuration() time.Duration {
	if len(rm.timestamps) < 2 {
		return 0
	}
	return rm.timestamps[len(rm.timestamps)-1].Sub(rm.timestamps[0])
}

// PrintResourceReport prints a formatted resource usage report
func (rm *ResourceMonitor) PrintResourceReport() {
	report := rm.GetResourceReport()

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🖥️  RESOURCE USAGE REPORT")
	fmt.Println(strings.Repeat("=", 60))

	fmt.Printf("🎯 Resource Limits:\n")
	fmt.Printf("   └─ Max CPU:           %.1f%%\n", report.MaxCPUPercent)
	fmt.Printf("   └─ Max Memory:        %.1f MB\n", report.MaxMemoryMB)
	fmt.Println()

	fmt.Printf("📊 Actual Usage:\n")
	fmt.Printf("   └─ Avg CPU:           %.1f%%\n", report.AvgCPUUsage)
	fmt.Printf("   └─ Peak CPU:          %.1f%%\n", report.MaxCPUUsage)
	fmt.Printf("   └─ Avg Memory:        %.1f MB\n", report.AvgMemoryUsage)
	fmt.Printf("   └─ Peak Memory:       %.1f MB\n", report.PeakMemoryUsage)
	fmt.Println()

	fmt.Printf("🔧 System Info:\n")
	fmt.Printf("   └─ CPUs Available:    %d\n", report.NumCPU)
	fmt.Printf("   └─ Goroutines:        %d\n", report.NumGoroutines)
	fmt.Printf("   └─ Go Version:        %s\n", report.GoVersion)
	fmt.Printf("   └─ Sample Count:      %d\n", report.SampleCount)
	fmt.Printf("   └─ Monitor Duration:  %v\n", report.MonitorDuration)
	fmt.Println()

	// Resource compliance check
	cpuCompliance := report.MaxCPUUsage <= report.MaxCPUPercent
	memCompliance := report.PeakMemoryUsage <= report.MaxMemoryMB

	fmt.Printf("✅ Compliance Check:\n")
	if cpuCompliance {
		fmt.Printf("   └─ CPU: ✅ Within limits\n")
	} else {
		fmt.Printf("   └─ CPU: ❌ Exceeded limits (%.1f%% > %.1f%%)\n",
			report.MaxCPUUsage, report.MaxCPUPercent)
	}

	if memCompliance {
		fmt.Printf("   └─ Memory: ✅ Within limits\n")
	} else {
		fmt.Printf("   └─ Memory: ❌ Exceeded limits (%.1f MB > %.1f MB)\n",
			report.PeakMemoryUsage, report.MaxMemoryMB)
	}

	fmt.Println(strings.Repeat("=", 60))
}

// ResourceReport holds comprehensive resource usage information
type ResourceReport struct {
	// Limits
	MaxCPUPercent float64 `json:"max_cpu_percent"`
	MaxMemoryMB   float64 `json:"max_memory_mb"`

	// Actual usage
	AvgCPUUsage     float64 `json:"avg_cpu_usage"`
	MaxCPUUsage     float64 `json:"max_cpu_usage"`
	AvgMemoryUsage  float64 `json:"avg_memory_usage"`
	PeakMemoryUsage float64 `json:"peak_memory_usage"`

	// Monitoring metadata
	SampleCount     int           `json:"sample_count"`
	MonitorDuration time.Duration `json:"monitor_duration"`

	// System info
	StartMemStats runtime.MemStats `json:"start_mem_stats"`
	EndMemStats   runtime.MemStats `json:"end_mem_stats"`
	NumGoroutines int              `json:"num_goroutines"`
	NumCPU        int              `json:"num_cpu"`
	GoVersion     string           `json:"go_version"`
}

// IsCompliant returns true if resource usage stayed within limits
func (rr *ResourceReport) IsCompliant() bool {
	cpuCompliant := rr.MaxCPUUsage <= rr.MaxCPUPercent
	memCompliant := rr.PeakMemoryUsage <= rr.MaxMemoryMB
	return cpuCompliant && memCompliant
}

// GetComplianceScore returns a compliance score (0.0 to 1.0)
func (rr *ResourceReport) GetComplianceScore() float64 {
	cpuScore := 1.0
	if rr.MaxCPUUsage > rr.MaxCPUPercent {
		cpuScore = rr.MaxCPUPercent / rr.MaxCPUUsage
	}

	memScore := 1.0
	if rr.PeakMemoryUsage > rr.MaxMemoryMB {
		memScore = rr.MaxMemoryMB / rr.PeakMemoryUsage
	}

	return (cpuScore + memScore) / 2.0
}
