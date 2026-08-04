package heap

import (
	"container/heap"
	"sync"
	"testing"
)

const benchmarkSize = 1000

// Basic performance benchmarks for each heap implementation

func BenchmarkHeap_Push(b *testing.B) {
	h := NewHeap(func(a, b int) bool { return a < b })
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Push(i)
	}
}

func BenchmarkHeap_Pop(b *testing.B) {
	h := NewHeap(func(a, b int) bool { return a < b })
	for i := 0; i < b.N+benchmarkSize; i++ {
		h.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Pop()
	}
}

func BenchmarkHeap_Mixed(b *testing.B) {
	h := NewHeap(func(a, b int) bool { return a < b })
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h.Push(i % 1000)
		if h.Len() > benchmarkSize {
			h.Pop()
		}
	}
}

func BenchmarkThreadSafeHeap_Push(b *testing.B) {
	tsh := NewThreadSafeHeap(func(a, b int) bool { return a < b })
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tsh.Push(i)
	}
}

func BenchmarkThreadSafeHeap_Pop(b *testing.B) {
	tsh := NewThreadSafeHeap(func(a, b int) bool { return a < b })
	for i := 0; i < b.N+benchmarkSize; i++ {
		tsh.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tsh.Pop()
	}
}

func BenchmarkThreadSafeHeap_Mixed(b *testing.B) {
	tsh := NewThreadSafeHeap(func(a, b int) bool { return a < b })
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tsh.Push(i % 1000)
		if tsh.Len() > benchmarkSize {
			tsh.Pop()
		}
	}
}

func BenchmarkThreadSafeHeap_ReadOps(b *testing.B) {
	tsh := NewThreadSafeHeap(func(a, b int) bool { return a < b })
	for i := 0; i < benchmarkSize; i++ {
		tsh.Push(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = tsh.Len()
		if !tsh.IsEmpty() {
			_, _ = tsh.TryPeek()
		}
	}
}

func BenchmarkHeapWrapper_Embedded(b *testing.B) {
	hw := NewHeapWrapper(func(a, b int) bool { return a < b })
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		hw.Heap.Push(i)
		if hw.Len() > benchmarkSize {
			hw.Heap.Pop()
		}
	}
}

func BenchmarkHeapWrapper_StdLib(b *testing.B) {
	hw := NewHeapWrapper(func(a, b int) bool { return a < b })
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		heap.Push(hw, i)
		if hw.Len() > benchmarkSize {
			heap.Pop(hw)
		}
	}
}

// Concurrent benchmarks for thread-safe heap
func BenchmarkThreadSafeHeap_ReadHeavy(b *testing.B) {
	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })
	for i := 0; i < 1000; i++ {
		tsh.Push(i)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		readCount := 0
		for pb.Next() {
			readCount++
			if readCount%10 == 0 {
				tsh.Push(readCount)
			} else {
				_ = tsh.Len()
				if !tsh.IsEmpty() {
					_, _ = tsh.TryPeek()
				}
			}
		}
	})
}

func BenchmarkThreadSafeHeap_WriteHeavy(b *testing.B) {
	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		writeCount := 0
		for pb.Next() {
			writeCount++
			if writeCount%10 == 0 {
				_ = tsh.Len()
			} else {
				tsh.Push(writeCount)
				if tsh.Len() > 100 {
					tsh.TryPop()
				}
			}
		}
	})
}

// Filling a heap of known size, growing from empty versus preallocated.
func BenchmarkHeap_FillGrowing(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		h := NewHeap(func(a, b int) bool { return a < b })
		for j := range benchmarkSize {
			h.Push(j)
		}
	}
}

func BenchmarkHeap_FillPreallocated(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		h := NewHeapWithCapacity(func(a, b int) bool { return a < b }, benchmarkSize)
		for j := range benchmarkSize {
			h.Push(j)
		}
	}
}

// Memory allocation benchmarks
func BenchmarkMemory_Heap(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		h := NewHeap(func(a, b int) bool { return a < b })
		for j := 0; j < 100; j++ {
			h.Push(j)
		}
		for h.Len() > 0 {
			h.Pop()
		}
	}
}

func BenchmarkMemory_ThreadSafeHeap(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tsh := NewThreadSafeHeap(func(a, b int) bool { return a < b })
		for j := 0; j < 100; j++ {
			tsh.Push(j)
		}
		for tsh.Len() > 0 {
			tsh.Pop()
		}
	}
}

// Concurrent stress test
func BenchmarkThreadSafeHeap_Concurrent(b *testing.B) {
	tsh := NewThreadSafeHeap(func(i, j int) bool { return i < j })
	for i := 0; i < 1000; i++ {
		tsh.Push(i)
	}

	b.ResetTimer()
	var wg sync.WaitGroup

	// Start multiple reader goroutines
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < b.N/4; j++ {
				_ = tsh.Len()
				_, _ = tsh.TryPeek()
			}
		}()
	}

	// Start one writer goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < b.N/4; j++ {
			tsh.Push(j)
			if tsh.Len() > 1000 {
				tsh.TryPop()
			}
		}
	}()

	wg.Wait()
}
