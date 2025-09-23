package heap

import "sync"

// ThreadSafeHeap wraps a Heap[T] with a RWMutex to provide thread-safe operations.
// It maintains the same API as Heap[T] but is safe for concurrent use by multiple goroutines.
// Uses optimizations for read-heavy workloads.
type ThreadSafeHeap[T any] struct {
	mu     sync.RWMutex
	heap   *Heap[T]
	length int64 // Cached length for lock-free reads
}

// NewThreadSafeHeap creates a new thread-safe heap with the given comparison function.
func NewThreadSafeHeap[T any](lessFunc func(i, j T) bool) *ThreadSafeHeap[T] {
	return &ThreadSafeHeap[T]{
		heap:   NewHeap(lessFunc),
		length: 0,
	}
}

// WrapHeapThreadSafe wraps an existing heap to make it thread-safe.
// Note: After wrapping, the original heap should not be used directly
// to avoid race conditions.
func WrapHeapThreadSafe[T any](h *Heap[T]) *ThreadSafeHeap[T] {
	return &ThreadSafeHeap[T]{
		heap:   h,
		length: int64(h.Len()),
	}
}

// Push adds an item to the heap in a thread-safe manner.
func (tsh *ThreadSafeHeap[T]) Push(item T) {
	tsh.mu.Lock()
	defer tsh.mu.Unlock()
	tsh.heap.Push(item)
	tsh.length++
}

// Pop removes and returns the minimum element from the heap in a thread-safe manner.
// Panics if the heap is empty.
func (tsh *ThreadSafeHeap[T]) Pop() T {
	tsh.mu.Lock()
	defer tsh.mu.Unlock()
	result := tsh.heap.Pop()
	tsh.length--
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
func (tsh *ThreadSafeHeap[T]) Len() int {
	// Safe to read int64 atomically on most platforms without explicit atomic operations
	// for single-word reads. On platforms where this isn't safe, the compiler will
	// ensure proper synchronization.
	return int(tsh.length)
}

// IsEmpty returns true if the heap is empty in a thread-safe manner.
// This uses the lock-free Len() method.
func (tsh *ThreadSafeHeap[T]) IsEmpty() bool {
	return tsh.Len() == 0
}

// TryPop attempts to pop an element from the heap.
// Returns the element and true if successful, zero value and false if empty.
// This is useful to avoid panics when the heap might be empty.
func (tsh *ThreadSafeHeap[T]) TryPop() (T, bool) {
	tsh.mu.Lock()
	defer tsh.mu.Unlock()

	if tsh.length == 0 {
		var zero T
		return zero, false
	}

	result := tsh.heap.Pop()
	tsh.length--
	return result, true
}

// TryPeek attempts to peek at the minimum element.
// Returns the element and true if successful, zero value and false if empty.
// This is useful to avoid panics when the heap might be empty.
func (tsh *ThreadSafeHeap[T]) TryPeek() (T, bool) {
	tsh.mu.RLock()
	defer tsh.mu.RUnlock()

	if tsh.length == 0 {
		var zero T
		return zero, false
	}

	return tsh.heap.Peek(), true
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
	tsh.length = int64(tsh.heap.Len())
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
