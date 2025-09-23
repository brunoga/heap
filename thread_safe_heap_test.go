package heap

import (
	"math/rand"
	"sync"
	"testing"
	"time"
)

func TestThreadSafeHeap_BasicOperations(t *testing.T) {
	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })

	// Test basic operations
	tsh.Push(3)
	tsh.Push(1)
	tsh.Push(4)
	tsh.Push(2)

	if tsh.Len() != 4 {
		t.Fatalf("expected length 4, got %d", tsh.Len())
	}

	if tsh.IsEmpty() {
		t.Fatalf("expected heap not to be empty")
	}

	// Test peek
	min := tsh.Peek()
	if min != 1 {
		t.Fatalf("expected min 1, got %d", min)
	}

	// Test pop order
	expected := []int{1, 2, 3, 4}
	for i, exp := range expected {
		if got := tsh.Pop(); got != exp {
			t.Fatalf("pop %d: expected %d, got %d", i, exp, got)
		}
	}

	if !tsh.IsEmpty() {
		t.Fatalf("expected heap to be empty")
	}
}

func TestThreadSafeHeap_TryOperations(t *testing.T) {
	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })

	// Test TryPop on empty heap
	if val, ok := tsh.TryPop(); ok {
		t.Fatalf("expected TryPop to fail on empty heap, got %d", val)
	}

	// Test TryPeek on empty heap
	if val, ok := tsh.TryPeek(); ok {
		t.Fatalf("expected TryPeek to fail on empty heap, got %d", val)
	}

	// Add elements and test successful operations
	tsh.Push(5)
	tsh.Push(2)

	if val, ok := tsh.TryPeek(); !ok || val != 2 {
		t.Fatalf("expected TryPeek to return 2, got %d, %v", val, ok)
	}

	if val, ok := tsh.TryPop(); !ok || val != 2 {
		t.Fatalf("expected TryPop to return 2, got %d, %v", val, ok)
	}

	if val, ok := tsh.TryPop(); !ok || val != 5 {
		t.Fatalf("expected TryPop to return 5, got %d, %v", val, ok)
	}
}

func TestThreadSafeHeap_WithLock(t *testing.T) {
	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })

	// Test batch operations with WithLock
	tsh.WithLock(func(h *Heap[int]) {
		h.Push(10)
		h.Push(5)
		h.Push(15)
		// All pushes happen atomically
	})

	if tsh.Len() != 3 {
		t.Fatalf("expected length 3, got %d", tsh.Len())
	}

	// Test read operations with WithRLock
	var min, length int
	tsh.WithRLock(func(h *Heap[int]) {
		min = h.Peek()
		length = h.Len()
	})

	if min != 5 || length != 3 {
		t.Fatalf("expected min=5, len=3, got min=%d, len=%d", min, length)
	}
}

func TestThreadSafeHeap_ConcurrentPushPop(t *testing.T) {
	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })

	const numGoroutines = 10
	const itemsPerGoroutine = 100

	var wg sync.WaitGroup

	// Start multiple goroutines pushing items
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(start int) {
			defer wg.Done()
			for j := 0; j < itemsPerGoroutine; j++ {
				tsh.Push(start*itemsPerGoroutine + j)
			}
		}(i)
	}

	// Start multiple goroutines popping items
	popped := make([][]int, numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()
			var items []int

			// Pop some items (not all, to avoid blocking)
			for j := 0; j < itemsPerGoroutine/2; j++ {
				// Use a small delay to allow pushers to add items
				time.Sleep(time.Microsecond)
				if val, ok := tsh.TryPop(); ok {
					items = append(items, val)
				}
			}
			popped[goroutineID] = items
		}(i)
	}

	wg.Wait()

	// Verify that we still have a valid heap
	var lastPopped int = -1
	for tsh.Len() > 0 {
		current := tsh.Pop()
		if current < lastPopped {
			t.Fatalf("Heap property violated: %d came after %d", current, lastPopped)
		}
		lastPopped = current
	}

	// Just verify that we got some items from concurrent operations
	totalPopped := 0
	for _, items := range popped {
		totalPopped += len(items)
	}

	if totalPopped == 0 {
		t.Fatalf("No items were popped by concurrent goroutines")
	}
}

func TestThreadSafeHeap_ConcurrentMixed(t *testing.T) {
	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })

	const numOperations = 1000
	var wg sync.WaitGroup

	// Goroutine 1: Random pushes
	wg.Add(1)
	go func() {
		defer wg.Done()
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		for i := 0; i < numOperations; i++ {
			tsh.Push(r.Intn(1000))
			time.Sleep(time.Microsecond)
		}
	}()

	// Goroutine 2: Pop when available
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < numOperations/2; i++ {
			tsh.TryPop()
			time.Sleep(time.Microsecond * 2)
		}
	}()

	// Goroutine 3: Peek operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < numOperations; i++ {
			tsh.TryPeek()
			time.Sleep(time.Microsecond)
		}
	}()

	// Goroutine 4: Length checks
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < numOperations; i++ {
			tsh.Len()
			tsh.IsEmpty()
			time.Sleep(time.Microsecond)
		}
	}()

	wg.Wait()

	// Verify final heap is still valid
	var last int = -1
	for tsh.Len() > 0 {
		current := tsh.Pop()
		if current < last {
			t.Fatalf("Final heap property violated: %d came after %d", current, last)
		}
		last = current
	}
}

func TestThreadSafeHeap_WrapExisting(t *testing.T) {
	// Create a regular heap
	h := NewHeap(func(i, j int) bool { return i < j })
	h.Push(3)
	h.Push(1)
	h.Push(2)

	// Wrap it for thread safety
	tsh := WrapHeapThreadSafe(h)

	if tsh.Len() != 3 {
		t.Fatalf("expected length 3, got %d", tsh.Len())
	}

	min := tsh.Pop()
	if min != 1 {
		t.Fatalf("expected min 1, got %d", min)
	}
}
