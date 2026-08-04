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
//
// Because heap.Interface requires Push(any) and Pop() any, those two methods
// shadow the type-safe Push and Pop of the embedded Heap[T]. Push handles this
// safely and behaves identically either way, but Pop cannot: as a heap.Interface
// method it has to remove the *last* element rather than the minimum, which is
// what container/heap expects after it has swapped the minimum into that slot.
// To remove the minimum, call heap.Pop(hw) or hw.Heap.Pop(); hw.Pop() alone is
// the low-level hook and returns the wrong element.
type HeapWrapper[T any] struct {
	*Heap[T]
}

// HeapWrapper must satisfy the standard library interface it exists to bridge.
var _ heap.Interface = (*HeapWrapper[int])(nil)

// NewHeapWrapper creates a new wrapper around a type-safe heap that implements heap.Interface.
func NewHeapWrapper[T any](lessFunc func(i, j T) bool) *HeapWrapper[T] {
	return &HeapWrapper[T]{
		Heap: NewHeap(lessFunc),
	}
}

// WrapHeap wraps an existing type-safe heap to implement heap.Interface.
//
// Panics if h is nil.
func WrapHeap[T any](h *Heap[T]) *HeapWrapper[T] {
	if h == nil {
		panic("heap_wrapper: heap cannot be nil")
	}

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

// Push adds x to the heap, keeping the heap property intact.
// This satisfies heap.Interface, and it shadows the type-safe Push of the
// embedded Heap[T], so hw.Push(x) resolves here rather than there.
//
// It restores the heap property itself instead of only appending. That keeps a
// direct hw.Push(x) correct, and costs heap.Push() nothing: the up() pass it
// runs afterwards stops immediately on a heap that is already valid.
//
// Panics if x is not a T.
func (hw *HeapWrapper[T]) Push(x any) {
	item, ok := x.(T)
	if !ok {
		panic("heap_wrapper: invalid type assertion")
	}
	hw.Heap.Push(item)
}

// Pop removes and returns the last element from the slice.
// This is the low-level interface method - use heap.Pop() for proper heap semantics.
// This satisfies heap.Interface.
//
// It shadows the type-safe Pop of the embedded Heap[T] and does something
// different: container/heap swaps the minimum into the last slot before calling
// this, so returning the last element is what the interface requires. Calling
// hw.Pop() directly returns whatever happens to sit at the end of the heap,
// which is generally not the minimum. Use heap.Pop(hw) or hw.Heap.Pop().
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
