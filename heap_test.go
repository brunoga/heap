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
