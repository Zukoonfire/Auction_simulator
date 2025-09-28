package metrics

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// Timer handles precise timing measurements for the auction simulation
type Timer struct {
	startTime         time.Time
	endTime           time.Time
	firstAuctionStart time.Time
	lastAuctionEnd    time.Time
	checkpoints       map[string]time.Time
	durations         map[string]time.Duration
	mutex             sync.RWMutex
}

// NewTimer creates a new timer instance
func NewTimer() *Timer {
	return &Timer{
		checkpoints: make(map[string]time.Time),
		durations:   make(map[string]time.Duration),
	}
}

// StartSimulation marks the beginning of the entire simulation
func (t *Timer) StartSimulation() {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.startTime = time.Now()
	t.checkpoints["simulation_start"] = t.startTime
	fmt.Printf("⏱️  Simulation timer started at %s\n", t.startTime.Format("15:04:05.000"))
}

// EndSimulation marks the end of the entire simulation
func (t *Timer) EndSimulation() {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.endTime = time.Now()
	t.checkpoints["simulation_end"] = t.endTime

	if !t.startTime.IsZero() {
		t.durations["total_simulation"] = t.endTime.Sub(t.startTime)
	}

	fmt.Printf("⏱️  Simulation timer ended at %s\n", t.endTime.Format("15:04:05.000"))
}

// MarkFirstAuctionStart records when the first auction begins
func (t *Timer) MarkFirstAuctionStart() {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.firstAuctionStart = time.Now()
	t.checkpoints["first_auction_start"] = t.firstAuctionStart
	fmt.Printf("🏁 First auction started at %s\n", t.firstAuctionStart.Format("15:04:05.000"))
}

// MarkLastAuctionEnd records when the last auction completes
func (t *Timer) MarkLastAuctionEnd() {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.lastAuctionEnd = time.Now()
	t.checkpoints["last_auction_end"] = t.lastAuctionEnd

	if !t.firstAuctionStart.IsZero() {
		t.durations["auction_phase"] = t.lastAuctionEnd.Sub(t.firstAuctionStart)
	}

	fmt.Printf("🏁 Last auction completed at %s\n", t.lastAuctionEnd.Format("15:04:05.000"))
}

// AddCheckpoint adds a custom timing checkpoint
func (t *Timer) AddCheckpoint(name string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	t.checkpoints[name] = time.Now()
	fmt.Printf(" Checkpoint '%s' at %s\n", name, t.checkpoints[name].Format("15:04:05.000"))
}

// MeasureDuration calculates and stores the duration between two checkpoints
func (t *Timer) MeasureDuration(startCheckpoint, endCheckpoint, durationName string) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	startTime, startExists := t.checkpoints[startCheckpoint]
	endTime, endExists := t.checkpoints[endCheckpoint]

	if !startExists {
		return fmt.Errorf("start checkpoint '%s' not found", startCheckpoint)
	}

	if !endExists {
		return fmt.Errorf("end checkpoint '%s' not found", endCheckpoint)
	}

	t.durations[durationName] = endTime.Sub(startTime)
	return nil
}

// GetTotalDuration returns the total simulation duration
func (t *Timer) GetTotalDuration() time.Duration {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	if duration, exists := t.durations["total_simulation"]; exists {
		return duration
	}

	if !t.startTime.IsZero() && !t.endTime.IsZero() {
		return t.endTime.Sub(t.startTime)
	}

	return 0
}

// GetAuctionPhaseDuration returns the duration from first auction start to last auction end
func (t *Timer) GetAuctionPhaseDuration() time.Duration {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	if duration, exists := t.durations["auction_phase"]; exists {
		return duration
	}

	if !t.firstAuctionStart.IsZero() && !t.lastAuctionEnd.IsZero() {
		return t.lastAuctionEnd.Sub(t.firstAuctionStart)
	}

	return 0
}

// GetDuration returns a specific measured duration
func (t *Timer) GetDuration(name string) (time.Duration, bool) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	duration, exists := t.durations[name]
	return duration, exists
}

// GetCheckpoint returns a specific checkpoint time
func (t *Timer) GetCheckpoint(name string) (time.Time, bool) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	checkpoint, exists := t.checkpoints[name]
	return checkpoint, exists
}

// GetElapsedTime returns time elapsed since simulation start
func (t *Timer) GetElapsedTime() time.Duration {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	if t.startTime.IsZero() {
		return 0
	}

	return time.Since(t.startTime)
}

// GetElapsedAuctionTime returns time elapsed since first auction started
func (t *Timer) GetElapsedAuctionTime() time.Duration {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	if t.firstAuctionStart.IsZero() {
		return 0
	}

	return time.Since(t.firstAuctionStart)
}

// GenerateTimingReport creates a comprehensive timing report
func (t *Timer) GenerateTimingReport() *TimingReport {
	t.mutex.RLock()
	defer t.mutex.RUnlock()

	report := &TimingReport{
		StartTime:            t.startTime,
		EndTime:              t.endTime,
		FirstAuctionStart:    t.firstAuctionStart,
		LastAuctionEnd:       t.lastAuctionEnd,
		TotalDuration:        t.GetTotalDuration(),
		AuctionPhaseDuration: t.GetAuctionPhaseDuration(),
		Checkpoints:          make(map[string]time.Time),
		Durations:            make(map[string]time.Duration),
	}

	// Copy checkpoints and durations
	for name, checkpoint := range t.checkpoints {
		report.Checkpoints[name] = checkpoint
	}

	for name, duration := range t.durations {
		report.Durations[name] = duration
	}

	return report
}

// PrintTimingReport prints a formatted timing report to console
func (t *Timer) PrintTimingReport() {

	fmt.Println("⏱️  TIMING REPORT")
	fmt.Println(strings.Repeat("=", 60))

	t.mutex.RLock()
	defer t.mutex.RUnlock()

	if !t.startTime.IsZero() {
		fmt.Printf("🏁 Simulation Start:      %s\n", t.startTime.Format("15:04:05.000"))
	}

	if !t.firstAuctionStart.IsZero() {
		fmt.Printf("🎯 First Auction Start:  %s\n", t.firstAuctionStart.Format("15:04:05.000"))
	}

	if !t.lastAuctionEnd.IsZero() {
		fmt.Printf("🏆 Last Auction End:     %s\n", t.lastAuctionEnd.Format("15:04:05.000"))
	}

	if !t.endTime.IsZero() {
		fmt.Printf("🏁 Simulation End:       %s\n", t.endTime.Format("15:04:05.000"))
	}

	fmt.Println()
	fmt.Println("📊 DURATIONS:")

	auctionDuration := t.GetAuctionPhaseDuration()
	if auctionDuration > 0 {
		fmt.Printf("⭐ AUCTION PHASE:        %v\n", auctionDuration)
		fmt.Printf("   └─ Milliseconds:      %d ms\n", auctionDuration.Milliseconds())
		fmt.Printf("   └─ Seconds:           %.3f s\n", auctionDuration.Seconds())
	}

	totalDuration := t.GetTotalDuration()
	if totalDuration > 0 {
		fmt.Printf("📈 Total Simulation:     %v\n", totalDuration)
		fmt.Printf("   └─ Milliseconds:      %d ms\n", totalDuration.Milliseconds())
		fmt.Printf("   └─ Seconds:           %.3f s\n", totalDuration.Seconds())
	}

	// Print other custom durations
	for name, duration := range t.durations {
		if name != "auction_phase" && name != "total_simulation" {
			fmt.Printf("🔍 %s: %v\n", name, duration)
		}
	}

}

// TimingReport holds comprehensive timing information
type TimingReport struct {
	StartTime            time.Time                `json:"start_time"`
	EndTime              time.Time                `json:"end_time"`
	FirstAuctionStart    time.Time                `json:"first_auction_start"`
	LastAuctionEnd       time.Time                `json:"last_auction_end"`
	TotalDuration        time.Duration            `json:"total_duration"`
	AuctionPhaseDuration time.Duration            `json:"auction_phase_duration"`
	Checkpoints          map[string]time.Time     `json:"checkpoints"`
	Durations            map[string]time.Duration `json:"durations"`
}

// FormatDuration formats a duration in a human-readable way
func FormatDuration(d time.Duration) string {
	if d < time.Millisecond {
		return fmt.Sprintf("%.3f μs", float64(d.Nanoseconds())/1000)
	} else if d < time.Second {
		return fmt.Sprintf("%.3f ms", float64(d.Nanoseconds())/1000000)
	} else if d < time.Minute {
		return fmt.Sprintf("%.3f s", d.Seconds())
	} else {
		return fmt.Sprintf("%.2f min", d.Minutes())
	}
}

// GetTimingStatistics returns basic timing statistics
func (tr *TimingReport) GetTimingStatistics() map[string]string {
	stats := make(map[string]string)

	if tr.AuctionPhaseDuration > 0 {
		stats["auction_phase_ms"] = fmt.Sprintf("%d", tr.AuctionPhaseDuration.Milliseconds())
		stats["auction_phase_s"] = fmt.Sprintf("%.3f", tr.AuctionPhaseDuration.Seconds())
		stats["auction_phase_formatted"] = FormatDuration(tr.AuctionPhaseDuration)
	}

	if tr.TotalDuration > 0 {
		stats["total_duration_ms"] = fmt.Sprintf("%d", tr.TotalDuration.Milliseconds())
		stats["total_duration_s"] = fmt.Sprintf("%.3f", tr.TotalDuration.Seconds())
		stats["total_duration_formatted"] = FormatDuration(tr.TotalDuration)
	}

	return stats
}
