package heap

import (
	"testing"
)

func TestHeap_PushPop(t *testing.T) {
	h := NewHeap(func(i, j int) bool { return i < j })

	h.Push(3)
	h.Push(1)
	h.Push(2)

	if h.Len() != 3 {
		t.Fatalf("expected length 3, got %d", h.Len())
	}

	if item := h.Pop(); item != 1 {
		t.Fatalf("expected 1, got %d", item)
	}

	if item := h.Pop(); item != 2 {
		t.Fatalf("expected 2, got %d", item)
	}

	if item := h.Pop(); item != 3 {
		t.Fatalf("expected 3, got %d", item)
	}

	if h.Len() != 0 {
		t.Fatalf("expected length 0, got %d", h.Len())
	}
}

func TestHeap_Peek(t *testing.T) {
	h := NewHeap(func(i, j int) bool { return i < j })

	h.Push(3)
	h.Push(1)
	h.Push(2)

	if item := h.Peek(); item != 1 {
		t.Fatalf("expected 1, got %d", item)
	}

	if h.Len() != 3 {
		t.Fatalf("expected length 3, got %d", h.Len())
	}
}

func TestHeap_EmptyPop(t *testing.T) {
	h := NewHeap(func(i, j int) bool { return i < j })

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic on empty pop")
		}
	}()

	h.Pop()
}

func TestHeap_NewWithCapacity(t *testing.T) {
	h := NewHeapWithCapacity(func(i, j int) bool { return i < j }, 16)

	if !h.IsEmpty() {
		t.Fatalf("expected a new heap to be empty, got length %d", h.Len())
	}
	if got := cap(h.data); got < 16 {
		t.Fatalf("expected capacity of at least 16, got %d", got)
	}

	// Filling up to the reserved capacity must not reallocate.
	backing := &h.data[:1][0]
	for i := range 16 {
		h.Push(16 - i)
	}
	if &h.data[0] != backing {
		t.Errorf("expected no reallocation while within the reserved capacity")
	}

	if min := h.Peek(); min != 1 {
		t.Errorf("expected min 1, got %d", min)
	}

	t.Run("negative capacity", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected panic on negative capacity")
			}
		}()

		NewHeapWithCapacity(func(i, j int) bool { return i < j }, -1)
	})

	t.Run("thread safe variant", func(t *testing.T) {
		tsh := NewThreadSafeHeapWithCapacity(func(i, j int) bool { return i < j }, 8)
		tsh.Push(2)
		tsh.Push(1)

		if got, ok := tsh.TryPeek(); !ok || got != 1 {
			t.Errorf("expected min 1, got %d, %v", got, ok)
		}
		if got := cap(tsh.heap.data); got < 8 {
			t.Errorf("expected capacity of at least 8, got %d", got)
		}
	})
}

func TestHeap_IsEmpty(t *testing.T) {
	h := NewHeap(func(i, j int) bool { return i < j })

	if !h.IsEmpty() {
		t.Fatalf("expected a new heap to be empty")
	}

	h.Push(1)
	if h.IsEmpty() {
		t.Fatalf("expected heap not to be empty after a push")
	}

	h.Pop()
	if !h.IsEmpty() {
		t.Fatalf("expected heap to be empty after popping the only element")
	}
}

func TestHeap_TryOperations(t *testing.T) {
	h := NewHeap(func(i, j int) bool { return i < j })

	if val, ok := h.TryPop(); ok {
		t.Fatalf("expected TryPop to fail on empty heap, got %d", val)
	}
	if val, ok := h.TryPeek(); ok {
		t.Fatalf("expected TryPeek to fail on empty heap, got %d", val)
	}

	h.Push(5)
	h.Push(2)

	if val, ok := h.TryPeek(); !ok || val != 2 {
		t.Fatalf("expected TryPeek to return 2, got %d, %v", val, ok)
	}
	if h.Len() != 2 {
		t.Fatalf("expected TryPeek to leave the heap alone, got length %d", h.Len())
	}

	if val, ok := h.TryPop(); !ok || val != 2 {
		t.Fatalf("expected TryPop to return 2, got %d, %v", val, ok)
	}
	if val, ok := h.TryPop(); !ok || val != 5 {
		t.Fatalf("expected TryPop to return 5, got %d, %v", val, ok)
	}
	if val, ok := h.TryPop(); ok {
		t.Fatalf("expected TryPop to fail on drained heap, got %d", val)
	}
}

func TestHeap_Clear(t *testing.T) {
	values := []int{3, 1, 4, 2}

	h := NewHeap(func(i, j *int) bool { return *i < *j })
	for i := range values {
		h.Push(&values[i])
	}

	capBefore := cap(h.data)
	h.Clear()

	if !h.IsEmpty() {
		t.Fatalf("expected heap to be empty after Clear, got length %d", h.Len())
	}
	if cap(h.data) != capBefore {
		t.Errorf("expected Clear to keep capacity %d, got %d", capBefore, cap(h.data))
	}
	for i, item := range h.data[:capBefore] {
		if item != nil {
			t.Errorf("backing array slot %d still references a cleared element", i)
		}
	}

	// The heap must still be usable afterwards.
	h.Push(&values[0])
	if got, ok := h.TryPeek(); !ok || got != &values[0] {
		t.Errorf("expected the heap to be reusable after Clear")
	}
}

func TestThreadSafeHeap_Clear(t *testing.T) {
	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })

	tsh.Push(3)
	tsh.Push(1)
	tsh.Clear()

	if !tsh.IsEmpty() {
		t.Fatalf("expected heap to be empty after Clear, got length %d", tsh.Len())
	}
	if val, ok := tsh.TryPop(); ok {
		t.Fatalf("expected TryPop to fail after Clear, got %d", val)
	}

	tsh.Push(7)
	if tsh.Len() != 1 {
		t.Errorf("expected length 1 after pushing to a cleared heap, got %d", tsh.Len())
	}
}

// A nil lessFunc used to surface as a nil pointer dereference from inside up(),
// on the first Push rather than at the call site that got it wrong.
func TestHeap_NilLessFunc(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic on nil lessFunc")
		}
	}()

	NewHeap[int](nil)
}

func TestHeap_NilHeapWrapping(t *testing.T) {
	t.Run("WrapHeap", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected panic wrapping a nil heap")
			}
		}()

		WrapHeap[int](nil)
	})

	t.Run("WrapHeapThreadSafe", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Fatalf("expected panic wrapping a nil heap")
			}
		}()

		WrapHeapThreadSafe[int](nil)
	})
}

// Pop must not leave the removed element referenced by the backing array. The
// slot survives the reslice, so anything left there stays reachable for as long
// as the heap does.
func TestHeap_PopReleasesElements(t *testing.T) {
	values := []int{3, 1, 4, 2}

	h := NewHeap(func(i, j *int) bool { return *i < *j })
	for i := range values {
		h.Push(&values[i])
	}

	for h.Len() > 0 {
		h.Pop()
	}

	for i, item := range h.data[:cap(h.data)] {
		if item != nil {
			t.Errorf("backing array slot %d still references a popped element", i)
		}
	}
}

func TestHeap_EmptyPeek(t *testing.T) {
	h := NewHeap(func(i, j int) bool { return i < j })

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic on empty peek")
		}
	}()

	h.Peek()
}
