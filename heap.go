// Package heap provides a generic, type-safe heap implementation.
package heap

// Heap is a generic min-heap data structure. The heap property is maintained
// using a user-provided comparison function. For a min-heap, the function should
// return true if the first argument is less than the second.
//
// The zero value is not usable; use NewHeap to create a new instance.
//
// This implementation is not thread-safe. For concurrent use, see ThreadSafeHeap.
type Heap[T any] struct {
	data     []T               // underlying slice storing heap elements
	lessFunc func(i, j T) bool // comparison function defining heap ordering
}

// NewHeap creates a new heap with the given comparison function.
// For a min-heap, lessFunc should return true if i < j.
// For a max-heap, lessFunc should return true if i > j.
//
// Example:
//
//	minHeap := NewHeap(func(a, b int) bool { return a < b })
//	maxHeap := NewHeap(func(a, b int) bool { return a > b })
//
// Panics if lessFunc is nil, since a heap has no meaningful ordering without it.
func NewHeap[T any](lessFunc func(i, j T) bool) *Heap[T] {
	return NewHeapWithCapacity(lessFunc, 0)
}

// NewHeapWithCapacity creates a new heap like NewHeap, with room preallocated
// for at least capacity elements. Use it when the eventual size is roughly
// known: growing from empty reallocates and copies the backing array a
// logarithmic number of times, which this avoids.
//
// Example:
//
//	h := NewHeapWithCapacity(func(a, b int) bool { return a < b }, len(items))
//
// Panics if lessFunc is nil or capacity is negative.
func NewHeapWithCapacity[T any](lessFunc func(i, j T) bool, capacity int) *Heap[T] {
	if lessFunc == nil {
		panic("heap: lessFunc cannot be nil")
	}
	if capacity < 0 {
		panic("heap: capacity cannot be negative")
	}

	return &Heap[T]{
		data:     make([]T, 0, capacity),
		lessFunc: lessFunc,
	}
}

// Push adds an item to the heap, maintaining the heap property.
// Time complexity: O(log n)
func (h *Heap[T]) Push(item T) {
	h.data = append(h.data, item)
	h.up(len(h.data) - 1)
}

// Pop removes and returns the minimum element (root) from the heap.
// Panics if the heap is empty.
// Time complexity: O(log n)
func (h *Heap[T]) Pop() T {
	if len(h.data) == 0 {
		panic("heap is empty")
	}

	item := h.data[0]
	// Move last element to root and shrink slice
	last := len(h.data) - 1
	h.data[0] = h.data[last]
	// Clear the vacated slot before shrinking. It stays part of the backing
	// array, so leaving it populated would keep whatever it references alive
	// for as long as the heap itself does.
	var zero T
	h.data[last] = zero
	h.data = h.data[:last]
	// Restore heap property by bubbling down (only if heap is not empty)
	if len(h.data) > 0 {
		h.down(0)
	}

	return item
}

// Peek returns the minimum element without removing it from the heap.
// Panics if the heap is empty.
// Time complexity: O(1)
func (h *Heap[T]) Peek() T {
	if len(h.data) == 0 {
		panic("heap is empty")
	}
	return h.data[0]
}

// Len returns the number of elements in the heap.
// Time complexity: O(1)
func (h *Heap[T]) Len() int {
	return len(h.data)
}

// IsEmpty returns true if the heap has no elements.
// Time complexity: O(1)
func (h *Heap[T]) IsEmpty() bool {
	return len(h.data) == 0
}

// TryPop removes and returns the minimum element (root) from the heap.
// Returns the element and true if the heap had one, or the zero value and false
// if it was empty. Use this instead of Pop when the heap may be empty.
// Time complexity: O(log n)
func (h *Heap[T]) TryPop() (T, bool) {
	if len(h.data) == 0 {
		var zero T
		return zero, false
	}

	return h.Pop(), true
}

// TryPeek returns the minimum element without removing it from the heap.
// Returns the element and true if the heap had one, or the zero value and false
// if it was empty. Use this instead of Peek when the heap may be empty.
// Time complexity: O(1)
func (h *Heap[T]) TryPeek() (T, bool) {
	if len(h.data) == 0 {
		var zero T
		return zero, false
	}

	return h.Peek(), true
}

// Clear removes every element from the heap, keeping the allocated capacity so
// it can be refilled without reallocating. Elements are zeroed rather than just
// left behind the new length, so the heap stops referencing them.
// Time complexity: O(n)
func (h *Heap[T]) Clear() {
	clear(h.data)
	h.data = h.data[:0]
}

// up restores the heap property by moving element at index i up the tree
// until the heap property is satisfied. Used after inserting a new element.
func (h *Heap[T]) up(i int) {
	for {
		parent := (i - 1) / 2
		// Stop if we've reached the root or heap property is satisfied
		if parent == i || !h.lessFunc(h.data[i], h.data[parent]) {
			break
		}
		h.data[i], h.data[parent] = h.data[parent], h.data[i]
		i = parent
	}
}

// down restores the heap property by moving element at index i down the tree
// until the heap property is satisfied. Used after removing the root element.
func (h *Heap[T]) down(i int) {
	for {
		left := 2*i + 1
		right := 2*i + 2
		smallest := i

		// Find the smallest among node, left child, and right child
		if left < len(h.data) && h.lessFunc(h.data[left], h.data[smallest]) {
			smallest = left
		}
		if right < len(h.data) && h.lessFunc(h.data[right], h.data[smallest]) {
			smallest = right
		}

		// If the current node is already the smallest, heap property is satisfied
		if smallest == i {
			break
		}

		h.data[i], h.data[smallest] = h.data[smallest], h.data[i]
		i = smallest
	}
}
