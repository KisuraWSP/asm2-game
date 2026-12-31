package kit

import (
	"sync"
	"testing"
)

func TestThreadManagement(t *testing.T) {
	for _, start := range []func(func(*Worker)) *Thread{Start, StartThread} {
		entered := make(chan struct{})
		slept := true
		worker := start(func(w *Worker) {
			close(entered)
			slept = w.Sleep(60000)
		})
		defer worker.Cancel()
		<-entered
		if worker.JoinFor(1) || worker.State() != "running" {
			t.Fatal("premature completion")
		}
		var group sync.WaitGroup
		for i := 0; i < 8; i++ {
			group.Go(func() {
				worker.Cancel()
				_ = worker.State()
				_ = worker.Failure()
				if !worker.JoinFor(3000) {
					t.Error("join timed out")
				}
			})
		}
		group.Wait()
		worker.Join()
		if slept || worker.State() != "cancelled" || !worker.JoinFor(0) {
			t.Fatal("bad cancellation")
		}
	}
}

func TestTerminalStates(t *testing.T) {
	completed := Start(func(w *Worker) {
		if w.Cancelled() {
			panic("unexpected cancellation")
		}
	})
	completed.Join()
	completed.Cancel()
	if completed.State() != "completed" || completed.Failure() != "" {
		t.Fatal("completed worker changed state")
	}
	failed := StartThread(func(w *Worker) { panic("boom") })
	failed.Join()
	if failed.State() != "failed" || failed.Failure() != "boom" {
		t.Fatal("panic lost")
	}
}
