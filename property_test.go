package heap

import (
	"math/rand/v2"
	"slices"
	"sync"
	"testing"
)

// The tests in this file exercise the heap over randomised inputs rather than a
// handful of hardcoded sequences. Seeds are fixed so failures reproduce.

// checkInvariant verifies that every node sorts before both of its children,
// which is the property every operation is supposed to preserve.
func checkInvariant[T any](t *testing.T, h *Heap[T]) {
	t.Helper()

	for i := range h.data {
		for _, child := range []int{2*i + 1, 2*i + 2} {
			if child < len(h.data) && h.lessFunc(h.data[child], h.data[i]) {
				t.Fatalf("heap invariant violated: child %d sorts before parent %d", child, i)
			}
		}
	}
}

func TestHeap_PropertyOrdering(t *testing.T) {
	tests := []struct {
		name     string
		lessFunc func(i, j int) bool
		sortFunc func(a, b int) int
	}{
		{"min-heap", func(i, j int) bool { return i < j }, func(a, b int) int { return a - b }},
		{"max-heap", func(i, j int) bool { return i > j }, func(a, b int) int { return b - a }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := rand.New(rand.NewPCG(42, 1024))

			for trial := range 300 {
				size := r.IntN(200)

				h := NewHeap(tc.lessFunc)
				want := make([]int, 0, size)
				for range size {
					// A small range so duplicates are common: ties are where
					// comparison-based ordering usually goes wrong.
					v := r.IntN(20)
					want = append(want, v)
					h.Push(v)
				}
				slices.SortFunc(want, tc.sortFunc)

				got := make([]int, 0, size)
				for h.Len() > 0 {
					got = append(got, h.Pop())
				}

				if !slices.Equal(got, want) {
					t.Fatalf("trial %d (size %d):\n got %v\nwant %v", trial, size, got, want)
				}
			}
		})
	}
}

// Pushes and pops interleaved at random, checked against a sorted reference
// after every single operation.
func TestHeap_PropertyInterleaved(t *testing.T) {
	r := rand.New(rand.NewPCG(7, 99))

	h := NewHeap(func(i, j int) bool { return i < j })
	var want []int

	for range 3000 {
		if len(want) == 0 || r.IntN(2) == 0 {
			v := r.IntN(1000)
			h.Push(v)
			want = append(want, v)
			slices.Sort(want)
		} else {
			got, ok := h.TryPop()
			if !ok {
				t.Fatalf("TryPop failed with %d elements queued", len(want))
			}
			if got != want[0] {
				t.Fatalf("popped %d, want %d", got, want[0])
			}
			want = want[1:]
		}

		if h.Len() != len(want) {
			t.Fatalf("length %d, want %d", h.Len(), len(want))
		}
		checkInvariant(t, h)
	}
}

// Ordering by one field of a struct, so most elements tie on the comparison.
func TestHeap_PropertyStructElements(t *testing.T) {
	type job struct {
		priority int
		id       int
	}

	r := rand.New(rand.NewPCG(3, 5))

	h := NewHeap(func(i, j job) bool { return i.priority < j.priority })
	var priorities []int

	for id := range 500 {
		p := r.IntN(5)
		h.Push(job{priority: p, id: id})
		priorities = append(priorities, p)
	}
	slices.Sort(priorities)

	for i := range priorities {
		got := h.Pop()
		if got.priority != priorities[i] {
			t.Fatalf("position %d: priority %d, want %d", i, got.priority, priorities[i])
		}
	}
}

// The cached length must still agree with the contents after concurrent use.
func TestThreadSafeHeap_LengthMatchesContents(t *testing.T) {
	const (
		writers        = 8
		itemsPerWriter = 500
	)

	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })

	var wg sync.WaitGroup
	for w := range writers {
		wg.Go(func() {
			for i := range itemsPerWriter {
				tsh.Push(w*itemsPerWriter + i)
			}
		})
	}

	var popped sync.Map
	for range writers {
		wg.Go(func() {
			for range itemsPerWriter / 2 {
				if v, ok := tsh.TryPop(); ok {
					popped.Store(v, true)
				}
				// Racy by nature; just must not corrupt anything.
				_ = tsh.Len()
				_ = tsh.IsEmpty()
			}
		})
	}
	wg.Wait()

	drained := 0
	prev := -1
	for {
		v, ok := tsh.TryPop()
		if !ok {
			break
		}
		if v < prev {
			t.Fatalf("heap property violated: %d came after %d", v, prev)
		}
		prev = v
		drained++
	}

	poppedCount := 0
	popped.Range(func(any, any) bool {
		poppedCount++
		return true
	})

	if total := drained + poppedCount; total != writers*itemsPerWriter {
		t.Errorf("accounted for %d items, want %d", total, writers*itemsPerWriter)
	}
	if !tsh.IsEmpty() || tsh.Len() != 0 {
		t.Errorf("expected an empty heap after draining, got length %d", tsh.Len())
	}
}
