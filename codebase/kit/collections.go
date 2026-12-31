package kit

import "slices"

type ArrayList[T any] struct{ items []T }

func NewArrayList[T any]() *ArrayList[T] { return &ArrayList[T]{} }
func (l *ArrayList[T]) Add(x T)          { l.items = append(l.items, x) }
func (l *ArrayList[T]) Get(i int) T      { return l.items[i] }
func (l *ArrayList[T]) Set(i int, x T)   { l.items[i] = x }
func (l *ArrayList[T]) RemoveAt(i int) T {
	old := l.items[i]
	l.items = slices.Delete(l.items, i, i+1)
	return old
}
func (l *ArrayList[T]) Size() int   { return len(l.items) }
func (l *ArrayList[T]) Clear()      { l.items = nil }
func (l *ArrayList[T]) Values() []T { return slices.Clone(l.items) }

type HashMap[K comparable, V any] struct{ data map[K]V }

func NewHashMap[K comparable, V any]() *HashMap[K, V] { return &HashMap[K, V]{} }
func (m *HashMap[K, V]) Put(k K, v V) {
	if m.data == nil {
		m.data = make(map[K]V)
	}
	m.data[k] = v
}
func (m *HashMap[K, V]) Get(k K) (V, bool)    { v, ok := m.data[k]; return v, ok }
func (m *HashMap[K, V]) ContainsKey(k K) bool { _, ok := m.data[k]; return ok }
func (m *HashMap[K, V]) Remove(k K)           { delete(m.data, k) }
func (m *HashMap[K, V]) Size() int            { return len(m.data) }
func (m *HashMap[K, V]) Clear()               { clear(m.data) }

type HashSet[T comparable] struct{ keys HashMap[T, struct{}] }

func NewHashSet[T comparable]() *HashSet[T] { return &HashSet[T]{} }
func (s *HashSet[T]) Add(x T) bool {
	if s.Contains(x) {
		return false
	}
	s.keys.Put(x, struct{}{})
	return true
}
func (s *HashSet[T]) Contains(x T) bool { return s.keys.ContainsKey(x) }
func (s *HashSet[T]) Remove(x T)        { s.keys.Remove(x) }
func (s *HashSet[T]) Size() int         { return s.keys.Size() }
func (s *HashSet[T]) Clear()            { s.keys.Clear() }
