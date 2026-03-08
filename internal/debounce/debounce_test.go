package debounce

import (
	"sync/atomic"
	"testing"
	"time"
)

func TestDebounceFiresOnce(t *testing.T) {
	var count int32

	d := New(50*time.Millisecond, func() {
		atomic.AddInt32(&count, 1)
	})

	// Trigger rapidly 10 times
	for i := 0; i < 10; i++ {
		d.Trigger()
		time.Sleep(5 * time.Millisecond)
	}

	// Wait for debounce to fire
	time.Sleep(200 * time.Millisecond)

	got := atomic.LoadInt32(&count)
	if got != 1 {
		t.Errorf("expected fn to be called once, got %d", got)
	}
}

func TestDebounceResets(t *testing.T) {
	var count int32
	fired := make(chan struct{})

	d := New(80*time.Millisecond, func() {
		atomic.AddInt32(&count, 1)
		select {
		case fired <- struct{}{}:
		default:
		}
	})

	d.Trigger()
	time.Sleep(200 * time.Millisecond) // let first fire

	d.Trigger()
	time.Sleep(200 * time.Millisecond) // let second fire

	got := atomic.LoadInt32(&count)
	if got != 2 {
		t.Errorf("expected fn to be called twice, got %d", got)
	}
	_ = fired
}

func TestDebounceStop(t *testing.T) {
	var count int32

	d := New(100*time.Millisecond, func() {
		atomic.AddInt32(&count, 1)
	})

	d.Trigger()
	d.Stop()

	time.Sleep(200 * time.Millisecond)

	got := atomic.LoadInt32(&count)
	if got != 0 {
		t.Errorf("expected fn not to be called after Stop, got %d", got)
	}
}

func TestTriggerImmediate(t *testing.T) {
	var count int32

	d := New(500*time.Millisecond, func() {
		atomic.AddInt32(&count, 1)
	})

	d.TriggerImmediate()

	// Should have fired synchronously — but TriggerImmediate calls fn in goroutine of AfterFunc timer reset
	// Actually our implementation calls fn() directly, so wait briefly
	time.Sleep(20 * time.Millisecond)

	got := atomic.LoadInt32(&count)
	if got != 1 {
		t.Errorf("expected fn called once immediately, got %d", got)
	}
}
