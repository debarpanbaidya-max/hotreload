package debounce

import (
	"sync"
	"time"
)

// Debouncer coalesces rapid calls into a single delayed call.
// Thread-safe.
type Debouncer struct {
	delay  time.Duration
	fn     func()
	mu     sync.Mutex
	timer  *time.Timer
}

// New creates a Debouncer that will call fn after delay has elapsed
// since the last call to Trigger.
func New(delay time.Duration, fn func()) *Debouncer {
	return &Debouncer{
		delay: delay,
		fn:    fn,
	}
}

// Trigger schedules fn to run after the debounce delay.
// If Trigger is called again before the delay expires,
// the timer resets and fn is delayed further.
func (d *Debouncer) Trigger() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.delay, func() {
		d.fn()
	})
}

// Stop cancels any pending invocation.
func (d *Debouncer) Stop() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}
}

// TriggerImmediate fires fn right now and cancels any pending timer.
// Useful for the initial build on startup.
func (d *Debouncer) TriggerImmediate() {
	d.Stop()
	d.fn()
}
