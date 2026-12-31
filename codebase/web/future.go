package web

import "asm2/codebase/kit"

// Future publishes the value only after Join synchronizes with the worker.
type Future[T any] struct {
	thread *kit.Thread
	value  T
}

func Async[T any](work func(*kit.Worker) T) *Future[T] {
	f := new(Future[T])
	f.thread = kit.Start(func(w *kit.Worker) { f.value = work(w) })
	return f
}

func (f *Future[T]) Cancel()             { f.thread.Cancel() }
func (f *Future[T]) Ready() bool         { return f.thread.Done() }
func (f *Future[T]) WaitFor(ms int) bool { return f.thread.JoinFor(ms) }
func (f *Future[T]) State() string       { return f.thread.State() }
func (f *Future[T]) Await() T {
	f.thread.Join()
	if f.thread.State() == "failed" {
		panic(f.thread.Failure())
	}
	return f.value
}
