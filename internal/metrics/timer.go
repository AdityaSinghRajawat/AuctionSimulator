package metrics

import (
	"fmt"
	"time"
)

// Timer tracks the wall-clock duration between the start of the first auction
// and the completion of the last auction.
type Timer struct {
	startTime time.Time
	endTime   time.Time
}

// NewTimer creates and returns a new Timer instance.
func NewTimer() *Timer {
	return &Timer{}
}

// Start records the current time as the start of execution.
func (t *Timer) Start() {
	t.startTime = time.Now()
}

// Stop records the current time as the end of execution.
func (t *Timer) Stop() {
	t.endTime = time.Now()
}

// Elapsed returns the duration between Start() and Stop().
func (t *Timer) Elapsed() time.Duration {
	return t.endTime.Sub(t.startTime)
}

// Report prints a formatted summary of the execution timing.
func (t *Timer) Report() {
	fmt.Println("════════════════════════════════════════════════")
	fmt.Println("  AUCTION SIMULATOR — EXECUTION REPORT")
	fmt.Println("════════════════════════════════════════════════")
	fmt.Printf("  Start Time : %s\n", t.startTime.Format(time.RFC3339Nano))
	fmt.Printf("  End Time   : %s\n", t.endTime.Format(time.RFC3339Nano))
	fmt.Printf("  Duration   : %s\n", t.Elapsed())
	fmt.Println("════════════════════════════════════════════════")
}
