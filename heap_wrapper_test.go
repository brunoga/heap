package heap

import (
	"container/heap"
	"testing"
)

func TestHeapWrapper_StdLibCompatibility(t *testing.T) {
	// Create a wrapper around our type-safe heap
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	// Test using standard library functions
	heap.Push(hw, 3)
	heap.Push(hw, 1)
	heap.Push(hw, 4)
	heap.Push(hw, 2)

	if hw.Len() != 4 {
		t.Fatalf("expected length 4, got %d", hw.Len())
	}

	// Pop using standard library function
	min := heap.Pop(hw).(int)
	if min != 1 {
		t.Fatalf("expected 1, got %d", min)
	}

	min = heap.Pop(hw).(int)
	if min != 2 {
		t.Fatalf("expected 2, got %d", min)
	}

	min = heap.Pop(hw).(int)
	if min != 3 {
		t.Fatalf("expected 3, got %d", min)
	}

	min = heap.Pop(hw).(int)
	if min != 4 {
		t.Fatalf("expected 4, got %d", min)
	}
}

func TestHeapWrapper_EmbeddedMethods(t *testing.T) {
	// Create a wrapper and use embedded heap methods
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	// Use embedded heap methods directly
	hw.Heap.Push(3)
	hw.Heap.Push(1)
	hw.Heap.Push(4)
	hw.Heap.Push(2)

	if hw.Len() != 4 {
		t.Fatalf("expected length 4, got %d", hw.Len())
	}

	// Peek without removing
	min := hw.Heap.Peek()
	if min != 1 {
		t.Fatalf("expected 1, got %d", min)
	}

	// Pop using embedded heap method
	min = hw.Heap.Pop()
	if min != 1 {
		t.Fatalf("expected 1, got %d", min)
	}

	min = hw.Heap.Pop()
	if min != 2 {
		t.Fatalf("expected 2, got %d", min)
	}
}

func TestHeapWrapper_MixedUsage(t *testing.T) {
	// Test mixing standard library and embedded heap methods
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	// Push using embedded heap method
	hw.Heap.Push(5)
	hw.Heap.Push(2)

	// Push using standard library
	heap.Push(hw, 8)
	heap.Push(hw, 1)

	if hw.Len() != 4 {
		t.Fatalf("expected length 4, got %d", hw.Len())
	}

	// Pop using standard library
	min := heap.Pop(hw).(int)
	if min != 1 {
		t.Fatalf("expected 1, got %d", min)
	}

	// Pop using embedded heap method
	min = hw.Heap.Pop()
	if min != 2 {
		t.Fatalf("expected 2, got %d", min)
	}
}

func TestHeapWrapper_WrapExistingHeap(t *testing.T) {
	// Create a regular type-safe heap
	h := NewHeap(func(i, j int) bool { return i < j })
	h.Push(3)
	h.Push(1)
	h.Push(2)

	// Wrap it
	hw := WrapHeap(h)

	// Now we can use standard library functions
	heap.Push(hw, 0)

	min := heap.Pop(hw).(int)
	if min != 0 {
		t.Fatalf("expected 0, got %d", min)
	}

	min = hw.Heap.Pop()
	if min != 1 {
		t.Fatalf("expected 1, got %d", min)
	}
}

func TestHeapWrapper_Fix(t *testing.T) {
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	heap.Push(hw, 3)
	heap.Push(hw, 1)
	heap.Push(hw, 4)
	heap.Push(hw, 2)

	// Manually change a value (this breaks heap property)
	hw.data[0] = 10

	// Fix the heap
	hw.Fix(0)

	// Verify heap property is restored
	min := heap.Pop(hw).(int)
	if min != 2 {
		t.Fatalf("expected 2, got %d", min)
	}
}

func TestHeapWrapper_Remove(t *testing.T) {
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	heap.Push(hw, 3)
	heap.Push(hw, 1)
	heap.Push(hw, 4)
	heap.Push(hw, 2)

	// Remove element at index 1
	removed := hw.Remove(1)

	if hw.Len() != 3 {
		t.Fatalf("expected length 3, got %d", hw.Len())
	}

	// Verify the minimum is still correct
	min := heap.Pop(hw).(int)
	if min != 1 {
		t.Fatalf("expected 1, got %d", min)
	}

	// The removed element should be one of the original values
	validValues := map[int]bool{1: true, 2: true, 3: true, 4: true}
	if !validValues[removed] {
		t.Fatalf("removed value %d is not valid", removed)
	}
}

// The interface Pop has the same obligation as Heap.Pop: clear the slot it
// gives up so the removed element is not pinned by the backing array.
// hw.Push resolves to the heap.Interface method rather than the embedded
// type-safe one, so it has to leave a valid heap behind on its own.
func TestHeapWrapper_DirectPushKeepsHeapValid(t *testing.T) {
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	hw.Push(5)
	hw.Push(1)
	hw.Push(3)

	if hw.Len() != 3 {
		t.Fatalf("expected length 3, got %d", hw.Len())
	}
	if min := hw.Heap.Peek(); min != 1 {
		t.Fatalf("expected min 1, got %d", min)
	}

	expected := []int{1, 3, 5}
	for i, exp := range expected {
		if got := hw.Heap.Pop(); got != exp {
			t.Fatalf("pop %d: expected %d, got %d", i, exp, got)
		}
	}
}

// Pushing through the interface method and through container/heap must be
// interchangeable.
func TestHeapWrapper_DirectAndStdLibPushInterop(t *testing.T) {
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	hw.Push(7)
	heap.Push(hw, 2)
	hw.Push(9)
	heap.Push(hw, 4)

	expected := []int{2, 4, 7, 9}
	for i, exp := range expected {
		if got := heap.Pop(hw).(int); got != exp {
			t.Fatalf("pop %d: expected %d, got %d", i, exp, got)
		}
	}
}

func TestHeapWrapper_Init(t *testing.T) {
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	// Populate the backing slice out of order, as if it had been built
	// elsewhere, then let Init establish the heap property.
	hw.data = []int{5, 3, 9, 1, 7}
	hw.Init()

	expected := []int{1, 3, 5, 7, 9}
	for i, exp := range expected {
		if got := heap.Pop(hw).(int); got != exp {
			t.Fatalf("pop %d: expected %d, got %d", i, exp, got)
		}
	}
}

func TestHeapWrapper_PopOnEmpty(t *testing.T) {
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic popping from an empty wrapper")
		}
	}()

	hw.Pop()
}

func TestHeapWrapper_PopReleasesElements(t *testing.T) {
	values := []int{3, 1, 4, 2}

	hw := NewHeapWrapper(func(i, j *int) bool { return *i < *j })
	for i := range values {
		heap.Push(hw, &values[i])
	}

	for hw.Len() > 0 {
		heap.Pop(hw)
	}

	for i, item := range hw.data[:cap(hw.data)] {
		if item != nil {
			t.Errorf("backing array slot %d still references a popped element", i)
		}
	}
}

func TestHeapWrapper_InvalidTypeAssertion(t *testing.T) {
	hw := NewHeapWrapper(func(i, j int) bool { return i < j })

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic on invalid type assertion")
		}
	}()

	// This should panic due to type assertion failure
	heap.Push(hw, "string") // Pushing string to int heap
}
