package heap

import (
	"sync"
	"sync/atomic"
)

// ThreadSafeHeap wraps a Heap[T] with a RWMutex to provide thread-safe operations.
// It maintains the same API as Heap[T] but is safe for concurrent use by multiple goroutines.
// Uses optimizations for read-heavy workloads.
type ThreadSafeHeap[T any] struct {
	mu   sync.RWMutex
	heap *Heap[T]

	// length mirrors heap.Len() so that Len and IsEmpty can be served without
	// taking the lock. It is only written while mu is held, but it is read
	// without it, so every access has to go through sync/atomic.
	length atomic.Int64
}

// NewThreadSafeHeap creates a new thread-safe heap with the given comparison function.
func NewThreadSafeHeap[T any](lessFunc func(i, j T) bool) *ThreadSafeHeap[T] {
	return NewThreadSafeHeapWithCapacity(lessFunc, 0)
}

// NewThreadSafeHeapWithCapacity creates a new thread-safe heap with room
// preallocated for at least capacity elements. See NewHeapWithCapacity.
func NewThreadSafeHeapWithCapacity[T any](lessFunc func(i, j T) bool, capacity int) *ThreadSafeHeap[T] {
	return &ThreadSafeHeap[T]{
		heap: NewHeapWithCapacity(lessFunc, capacity),
	}
}

// WrapHeapThreadSafe wraps an existing heap to make it thread-safe.
// Note: After wrapping, the original heap should not be used directly
// to avoid race conditions.
//
// Panics if h is nil.
func WrapHeapThreadSafe[T any](h *Heap[T]) *ThreadSafeHeap[T] {
	if h == nil {
		panic("heap: heap cannot be nil")
	}

	tsh := &ThreadSafeHeap[T]{
		heap: h,
	}
	tsh.length.Store(int64(h.Len()))

	return tsh
}

// Push adds an item to the heap in a thread-safe manner.
func (tsh *ThreadSafeHeap[T]) Push(item T) {
	tsh.mu.Lock()
	defer tsh.mu.Unlock()
	tsh.heap.Push(item)
	tsh.length.Store(int64(tsh.heap.Len()))
}

// Pop removes and returns the minimum element from the heap in a thread-safe manner.
// Panics if the heap is empty.
func (tsh *ThreadSafeHeap[T]) Pop() T {
	tsh.mu.Lock()
	defer tsh.mu.Unlock()
	result := tsh.heap.Pop()
	tsh.length.Store(int64(tsh.heap.Len()))
	return result
}

// Peek returns the minimum element without removing it in a thread-safe manner.
// Panics if the heap is empty.
func (tsh *ThreadSafeHeap[T]) Peek() T {
	tsh.mu.RLock()
	defer tsh.mu.RUnlock()
	return tsh.heap.Peek()
}

// Len returns the number of elements in the heap in a thread-safe manner.
// This uses a cached value for lock-free reads.
//
// Because no lock is taken, the result is a snapshot: it is accurate as of some
// point during the call, but another goroutine may have pushed or popped by the
// time it is returned. Use TryPop or TryPeek rather than checking Len first and
// acting on the answer, and use WithLock or WithRLock when several operations
// have to agree on one view of the heap.
func (tsh *ThreadSafeHeap[T]) Len() int {
	return int(tsh.length.Load())
}

// IsEmpty returns true if the heap is empty in a thread-safe manner.
// This uses the lock-free Len() method and carries the same caveat: the answer
// can be stale as soon as it is returned.
func (tsh *ThreadSafeHeap[T]) IsEmpty() bool {
	return tsh.Len() == 0
}

// TryPop attempts to pop an element from the heap.
// Returns the element and true if successful, zero value and false if empty.
// This is useful to avoid panics when the heap might be empty.
func (tsh *ThreadSafeHeap[T]) TryPop() (T, bool) {
	tsh.mu.Lock()
	defer tsh.mu.Unlock()

	if tsh.heap.Len() == 0 {
		var zero T
		return zero, false
	}

	result := tsh.heap.Pop()
	tsh.length.Store(int64(tsh.heap.Len()))
	return result, true
}

// TryPeek attempts to peek at the minimum element.
// Returns the element and true if successful, zero value and false if empty.
// This is useful to avoid panics when the heap might be empty.
func (tsh *ThreadSafeHeap[T]) TryPeek() (T, bool) {
	tsh.mu.RLock()
	defer tsh.mu.RUnlock()

	if tsh.heap.Len() == 0 {
		var zero T
		return zero, false
	}

	return tsh.heap.Peek(), true
}

// Clear removes every element from the heap in a thread-safe manner, keeping
// the allocated capacity for reuse.
func (tsh *ThreadSafeHeap[T]) Clear() {
	tsh.mu.Lock()
	defer tsh.mu.Unlock()

	tsh.heap.Clear()
	tsh.length.Store(0)
}

// WithLock provides exclusive access to the underlying heap for batch operations.
// The provided function is executed while holding the mutex.
// This is useful for performing multiple operations atomically.
//
// Example:
//
//	tsh.WithLock(func(h *Heap[int]) {
//	    h.Push(1)
//	    h.Push(2)
//	    // Both pushes happen atomically
//	})
func (tsh *ThreadSafeHeap[T]) WithLock(fn func(*Heap[T])) {
	tsh.mu.Lock()
	defer tsh.mu.Unlock()
	fn(tsh.heap)
	// Sync the cached length after the function executes
	tsh.length.Store(int64(tsh.heap.Len()))
}

// WithRLock provides read-only access to the underlying heap.
// The provided function is executed while holding the read mutex.
// This is useful for performing multiple read operations efficiently.
//
// Example:
//
//	var min, len int
//	tsh.WithRLock(func(h *Heap[int]) {
//	    min = h.Peek()
//	    len = h.Len()
//	    // Both reads happen under the same lock
//	})
func (tsh *ThreadSafeHeap[T]) WithRLock(fn func(*Heap[T])) {
	tsh.mu.RLock()
	defer tsh.mu.RUnlock()
	fn(tsh.heap)
}
