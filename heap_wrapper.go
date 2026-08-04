package heap

import (
	"container/heap"
)

// HeapWrapper wraps a type-safe Heap[T] to implement heap.Interface.
// This allows using the standard library's heap functions while maintaining
// type safety at the wrapper level.
//
// Note: The wrapper still requires type assertions when using heap.Push/heap.Pop
// from the standard library, but provides a bridge for interoperability.
type HeapWrapper[T any] struct {
	*Heap[T]
}

// NewHeapWrapper creates a new wrapper around a type-safe heap that implements heap.Interface.
func NewHeapWrapper[T any](lessFunc func(i, j T) bool) *HeapWrapper[T] {
	return &HeapWrapper[T]{
		Heap: NewHeap(lessFunc),
	}
}

// WrapHeap wraps an existing type-safe heap to implement heap.Interface.
func WrapHeap[T any](h *Heap[T]) *HeapWrapper[T] {
	return &HeapWrapper[T]{Heap: h}
}

// Less reports whether the element with index i should sort before index j.
// This satisfies sort.Interface (embedded in heap.Interface).
func (hw *HeapWrapper[T]) Less(i, j int) bool {
	return hw.lessFunc(hw.data[i], hw.data[j])
}

// Swap swaps the elements with indexes i and j.
// This satisfies sort.Interface (embedded in heap.Interface).
func (hw *HeapWrapper[T]) Swap(i, j int) {
	hw.data[i], hw.data[j] = hw.data[j], hw.data[i]
}

// Push adds x to the heap at the end of the slice.
// This is the low-level interface method - use heap.Push() for proper heap semantics.
// This satisfies heap.Interface.
func (hw *HeapWrapper[T]) Push(x any) {
	item, ok := x.(T)
	if !ok {
		panic("heap_wrapper: invalid type assertion")
	}
	// Just append - heap.Push() will handle the heap property restoration
	hw.data = append(hw.data, item)
}

// Pop removes and returns the last element from the slice.
// This is the low-level interface method - use heap.Pop() for proper heap semantics.
// This satisfies heap.Interface.
func (hw *HeapWrapper[T]) Pop() any {
	if len(hw.data) == 0 {
		panic("heap_wrapper: pop from empty heap")
	}
	old := hw.data
	n := len(old)
	item := old[n-1]
	// Clear the vacated slot before shrinking so the removed element is not
	// kept alive by the backing array. See Heap.Pop for the same reasoning.
	var zero T
	old[n-1] = zero
	hw.data = old[0 : n-1]
	return item
}

// Init initializes the heap using the standard library's heap.Init function.
// This is useful if you've manipulated the underlying slice directly.
func (hw *HeapWrapper[T]) Init() {
	heap.Init(hw)
}

// Fix re-establishes the heap ordering after the element at index i has changed its value.
func (hw *HeapWrapper[T]) Fix(i int) {
	heap.Fix(hw, i)
}

// Remove removes and returns the element at index i from the heap.
func (hw *HeapWrapper[T]) Remove(i int) T {
	result := heap.Remove(hw, i)
	return result.(T) // Type assertion required
}
