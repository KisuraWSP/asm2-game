package kit

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Worker exposes only the cooperative side of the cancellation protocol.
type Worker struct{ ctx context.Context }

func (w *Worker) Cancelled() bool { return w.ctx.Err() != nil }

// Sleep returns false when cancellation interrupts the delay.
func (w *Worker) Sleep(ms int) bool {
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-w.ctx.Done():
		return false
	case <-timer.C:
		return !w.Cancelled()
	}
}

type Thread struct {
	mu             sync.Mutex
	cancel         context.CancelFunc
	done           chan struct{}
	state, failure string
}

// Start runs a lightweight goroutine. StartThread pins the callback to
// one OS thread for its lifetime, for APIs requiring thread affinity.
func Start(run func(*Worker)) *Thread       { return start(false, run) }
func StartThread(run func(*Worker)) *Thread { return start(true, run) }
func start(pin bool, run func(*Worker)) *Thread {
	ctx, cancel := context.WithCancel(context.Background())
	t := &Thread{cancel: cancel, done: make(chan struct{}), state: "running"}
	go func() {
		defer func() {
			problem := recover()
			var message string
			if problem != nil {
				message = fmt.Sprint(problem)
			}
			t.mu.Lock()
			defer t.mu.Unlock()
			switch {
			case problem != nil:
				t.state, t.failure = "failed", message
			case ctx.Err() != nil:
				t.state = "cancelled"
			default:
				t.state = "completed"
			}
			cancel()
			close(t.done)
		}()
		if pin {
			runtime.LockOSThread()
			defer runtime.UnlockOSThread()
		}
		run(&Worker{ctx})
	}()
	return t
}
func (t *Thread) Cancel() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.state == "running" {
		t.state = "cancelling"
		t.cancel()
	}
}
func (t *Thread) State() string   { t.mu.Lock(); defer t.mu.Unlock(); return t.state }
func (t *Thread) Failure() string { t.mu.Lock(); defer t.mu.Unlock(); return t.failure }
func (t *Thread) Join()           { <-t.done }
func (t *Thread) JoinFor(ms int) bool {
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-t.done:
		return true
	case <-timer.C:
		select {
		case <-t.done:
			return true
		default:
			return false
		}
	}
}

// Context lets blocking Go operations observe worker cancellation.
func (w *Worker) Context() context.Context { return w.ctx }

// Done reports completion without allocating a timer for polling loops.
func (t *Thread) Done() bool {
	select {
	case <-t.done:
		return true
	default:
		return false
	}
}
