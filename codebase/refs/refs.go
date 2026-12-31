// Package refs stores typed accessors for asm2's Ptr[T] records.
// It never converts an address to an integer or uses unsafe memory.
package refs

// Handle hides the Go callback types, which asm2 cannot name as fields.
type Handle struct{ access any }
type binding[T any] struct {
	read  func() T
	write func(T)
}

func Bind[T any](read func() T, write func(T)) *Handle {
	return &Handle{binding[T]{read, write}}
}

func New[T any](value T) *Handle { return fromPointer(&value) }

// Index captures the element once, even if the caller later changes the index.
func Index[T any](values []T, index int) *Handle { return fromPointer(&values[index]) }

func fromPointer[T any](p *T) *Handle {
	return Bind(func() T { return *p }, func(v T) { *p = v })
}

func IsNil(h *Handle) bool { return h == nil }
func checked[T any](h *Handle) binding[T] {
	if h == nil {
		panic("cannot dereference a null Ptr")
	}
	b, ok := h.access.(binding[T])
	if !ok {
		panic("Ptr type does not match its handle")
	}
	return b
}

func Read[T any](h *Handle) T     { return checked[T](h).read() }
func Write[T any](h *Handle, v T) { checked[T](h).write(v) }
