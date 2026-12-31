// Package kit provides the runtime for codebase/kit.asm2.
package kit

import "reflect"

// Object gives copies of a handle shared identity. Like the collections,
// it is intended for single-owner use or externally synchronized access.
type Object[T any] struct{ value T }

func New[T any](value T) *Object[T]          { return &Object[T]{value} }
func (o *Object[T]) Get() T                  { return o.value }
func (o *Object[T]) Set(value T)             { o.value = value }
func (o *Object[T]) Update(change func(T) T) { o.value = change(o.value) }

// Method erases the receiver type but preserves the named contract and
// argument/result types, so implementations are interchangeable.
type Method[Contract, A, R any] struct{ call func(A) R }

func (m Method[C, A, R]) Invoke(arg A) R { return m.call(arg) }

func Bind[C, A, R, T any](_ C, _ A, _ R, self *Object[T], method func(T, A) R) Method[C, A, R] {
	return Method[C, A, R]{func(a A) R { return method(self.Get(), a) }}
}

// Mutator binds a state transition to one instance. Invoke returns the new state.
type Mutator[T, A any] struct {
	self   *Object[T]
	change func(T, A) T
}

func Mutate[T, A any](self *Object[T], change func(T, A) T) Mutator[T, A] {
	return Mutator[T, A]{self, change}
}

func (m Mutator[T, A]) Invoke(arg A) T {
	next := m.change(m.self.Get(), arg)
	m.self.Set(next)
	return next
}

// Provide binds a context or extension receiver once, without global state.
func Provide[C, A, R any](context C, f func(C, A) R) Method[C, A, R] {
	return Method[C, A, R]{func(a A) R { return f(context, a) }}
}

// Frozen is a shallow immutable value. Use value fields for full isolation.
type Frozen[T any] struct{ value T }

func Freeze[T any](v T) Frozen[T]                   { return Frozen[T]{v} }
func (v Frozen[T]) Get() T                          { return v.value }
func (v Frozen[T]) With(change func(T) T) Frozen[T] { return Freeze(change(v.value)) }
func (v Frozen[T]) Equal(other Frozen[T]) bool      { return reflect.DeepEqual(v.value, other.value) }

// Union's zero value is Left with the zero value of A.
type Union[A, B any] struct {
	left    A
	right   B
	isRight bool
}

func Left[A, B any](a A) Union[A, B]  { return Union[A, B]{left: a} }
func Right[A, B any](b B) Union[A, B] { return Union[A, B]{right: b, isRight: true} }
func (u Union[A, B]) IsRight() bool   { return u.isRight }
func Match[A, B, R any](u Union[A, B], left func(A) R, right func(B) R) R {
	if u.isRight {
		return right(u.right)
	}
	return left(u.left)
}

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}
func Filter[T any](xs []T, keep func(T) bool) []T {
	out := make([]T, 0, len(xs))
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}
func FlatMap[T, U any](xs []T, f func(T) []U) []U {
	out := make([]U, 0)
	for _, x := range xs {
		out = append(out, f(x)...)
	}
	return out
}
func Fold[T, A any](xs []T, seed A, f func(A, T) A) A {
	for _, x := range xs {
		seed = f(seed, x)
	}
	return seed
}
