# Generic Type-Safe Heap for Go

A high-performance, generic heap implementation that provides type safety, thread safety options, and compatibility with Go's standard library `container/heap` interface.

## Features

- **Type Safety**: Generic implementation using Go generics - no more `interface{}` or type assertions
- **Flexible Ordering**: Support for both min-heap and max-heap through custom comparison functions
- **Thread Safety**: Optional thread-safe version with optimized read operations
- **Standard Library Compatibility**: Wrapper for seamless integration with `container/heap`
- **Panic-Free Access**: `TryPop`/`TryPeek` on both heap types for when the heap may be empty
- **Preallocation**: `NewHeapWithCapacity` avoids the repeated regrowth of filling from empty

## Installation

```bash
go get github.com/brunoga/heap
```

## Quick Start

### Basic Heap Usage

```go
package main

import (
    "fmt"
    "github.com/brunoga/heap"
)

func main() {
    // Create a min-heap for integers
    minHeap := heap.NewHeap(func(a, b int) bool { return a < b })
    
    // Push some values
    minHeap.Push(3)
    minHeap.Push(1)
    minHeap.Push(4)
    minHeap.Push(2)
    
    // Pop values in sorted order
    for minHeap.Len() > 0 {
        fmt.Println(minHeap.Pop()) // Output: 1, 2, 3, 4
    }
}
```

### Max-Heap Example

```go
// Create a max-heap for integers
maxHeap := heap.NewHeap(func(a, b int) bool { return a > b })

maxHeap.Push(3)
maxHeap.Push(1)
maxHeap.Push(4)
maxHeap.Push(2)

fmt.Println(maxHeap.Pop()) // Output: 4 (largest first)
```

### Custom Types

```go
type Task struct {
    Name     string
    Priority int
}

// Priority queue (high priority first)
pq := heap.NewHeap(func(a, b Task) bool { 
    return a.Priority > b.Priority 
})

pq.Push(Task{"Low priority", 1})
pq.Push(Task{"High priority", 10})
pq.Push(Task{"Medium priority", 5})

task := pq.Pop()
fmt.Println(task.Name) // Output: "High priority"
```

## API Reference

### Core Heap (`heap.Heap[T]`)

#### Constructor
- `NewHeap[T](lessFunc func(T, T) bool) *Heap[T]` - Creates a new heap with custom comparison function
- `NewHeapWithCapacity[T](lessFunc func(T, T) bool, capacity int) *Heap[T]` - Same, with room preallocated for `capacity` elements

Both panic if `lessFunc` is nil, since a heap has no ordering without one.

#### Methods
- `Push(item T)` - Add an element (O(log n))
- `Pop() T` - Remove and return the root element, panics if empty (O(log n))
- `Peek() T` - Return the root element without removing it, panics if empty (O(1))
- `TryPop() (T, bool)` - Pop that reports emptiness instead of panicking (O(log n))
- `TryPeek() (T, bool)` - Peek that reports emptiness instead of panicking (O(1))
- `Len() int` - Return the number of elements (O(1))
- `IsEmpty() bool` - Report whether the heap has no elements (O(1))
- `Clear()` - Remove every element, keeping the allocated capacity (O(n))

`Pop` and `Clear` zero the slots they give up, so a heap of pointers does not
keep popped elements alive through its backing array.

### Thread-Safe Heap (`heap.ThreadSafeHeap[T]`)

Same API as `Heap[T]`, with every operation guarded, plus:

#### Constructor
- `NewThreadSafeHeap[T](lessFunc func(T, T) bool) *ThreadSafeHeap[T]`
- `NewThreadSafeHeapWithCapacity[T](lessFunc func(T, T) bool, capacity int) *ThreadSafeHeap[T]`
- `WrapHeapThreadSafe[T](h *Heap[T]) *ThreadSafeHeap[T]`

#### Additional Methods
- `WithLock(fn func(*Heap[T]))` - Execute function with exclusive access
- `WithRLock(fn func(*Heap[T]))` - Execute function with read-only access

### Standard Library Compatibility (`heap.HeapWrapper[T]`)

#### Constructor
- `NewHeapWrapper[T](lessFunc func(T, T) bool) *HeapWrapper[T]`
- `WrapHeap[T](h *Heap[T]) *HeapWrapper[T]`

#### Usage with `container/heap`

Both packages are called `heap`, so one of them has to be aliased:

```go
import (
    stdheap "container/heap"

    "github.com/brunoga/heap"
)

hw := heap.NewHeapWrapper(func(a, b int) bool { return a < b })

// Use standard library functions
stdheap.Push(hw, 42)
min := stdheap.Pop(hw).(int)

// Or use embedded heap methods (faster, and no type assertion)
hw.Heap.Push(42)
min := hw.Heap.Pop()
```

#### A note on `Push` and `Pop`

`heap.Interface` requires `Push(any)` and `Pop() any`, and those shadow the
type-safe `Push`/`Pop` of the embedded `Heap[T]`. So `hw.Push(x)` and `hw.Pop()`
resolve to the interface methods, not the ones you might expect:

- `hw.Push(x)` is safe. It restores the heap property itself, so it behaves the
  same as `stdheap.Push(hw, x)` and `hw.Heap.Push(x)`.
- **`hw.Pop()` is not what you want.** As a `heap.Interface` method it must
  remove the *last* element, because `container/heap` swaps the minimum into
  that slot before calling it. On its own it returns the wrong element. Use
  `stdheap.Pop(hw)` or `hw.Heap.Pop()` to remove the minimum.

## Performance

### Benchmarks

Median of 3 runs, `go1.26`, Intel Core Ultra 9 285K. Reproduce with
`go test -bench . -benchmem`; treat these as indicative, not as a spec.

| Benchmark                            | Regular Heap | Thread-Safe Heap |
|--------------------------------------|--------------|------------------|
| `Push`                               | 10.8 ns/op   | 35.8 ns/op       |
| `Pop`                                | 72.1 ns/op   | 85.2 ns/op       |
| `Mixed` (push, pop over 1000)        | 13.3 ns/op   | 55.7 ns/op       |
| `ReadOps` (`Len`+`IsEmpty`+`TryPeek`) | —           | 10.3 ns/op       |

`HeapWrapper` mixed push/pop over 1000 elements:

| Access path                    | Time       | Allocations       |
|--------------------------------|------------|-------------------|
| Embedded (`hw.Heap.Push/Pop`)  | 45.5 ns/op | 0 B/op, 0 allocs  |
| Standard library (`stdheap.*`) | 90.4 ns/op | 16 B/op, 1 alloc  |

Filling a 1000-element heap:

| Constructor              | Time        | Allocations           |
|--------------------------|-------------|-----------------------|
| `NewHeap`                | 6489 ns/op  | 25208 B/op, 12 allocs |
| `NewHeapWithCapacity`    | 3495 ns/op  | 8192 B/op, 1 alloc    |

### Performance Guidelines

1. **Single-threaded applications**: Use `Heap[T]` for best performance
2. **Multi-threaded applications**: Use `ThreadSafeHeap[T]` (reasonable overhead)
3. **Known size up front**: Use `NewHeapWithCapacity` - roughly 2x faster to fill and one allocation instead of twelve
4. **Standard library integration**: Use `HeapWrapper[T]` with embedded methods
5. **Avoid**: `HeapWrapper[T]` with standard library functions - roughly 2x slower, and boxing each element into `any` costs an allocation per push

## Thread Safety

The `ThreadSafeHeap[T]` implementation uses optimized RWMutex with several performance enhancements:

- **Cached Length**: `Len()` and `IsEmpty()` read an atomic counter, so they take no lock
- **Read-Write Locks**: Multiple concurrent readers, exclusive writers
- **Optimized for Read-Heavy Workloads**: Significant performance improvements for frequent size checks

Because `Len()` and `IsEmpty()` take no lock, their answer is a snapshot that
another goroutine can invalidate before you act on it. This is fine for metrics
and logging, but do not branch on it:

```go
// Wrong: the heap can be emptied between the check and the pop.
if !tsh.IsEmpty() {
    v := tsh.Pop() // may panic
}

// Right:
if v, ok := tsh.TryPop(); ok {
    // ...
}

// Or, when several operations need one consistent view:
tsh.WithLock(func(h *heap.Heap[int]) {
    // ...
})
```

### Concurrent Usage Example

```go
tsh := heap.NewThreadSafeHeap(func(a, b int) bool { return a < b })

// Safe to use from multiple goroutines
go func() {
    for i := 0; i < 1000; i++ {
        tsh.Push(i)
    }
}()

go func() {
    for range 1000 {
        if val, ok := tsh.TryPop(); ok {
            fmt.Println("Processed:", val)
            continue
        }
        // Nothing queued yet. Back off rather than spinning on the heap.
        time.Sleep(time.Millisecond)
    }
}()
```

## Examples

### Priority Queue for Job Scheduling

```go
type Job struct {
    ID       int
    Priority int
    Task     string
}

jobQueue := heap.NewThreadSafeHeap(func(a, b Job) bool {
    return a.Priority > b.Priority // Higher priority first
})

// Add jobs from multiple goroutines
jobQueue.Push(Job{1, 5, "Medium priority task"})
jobQueue.Push(Job{2, 10, "High priority task"})
jobQueue.Push(Job{3, 1, "Low priority task"})

// Process jobs in priority order. TryPop rather than IsEmpty + Pop, so a
// concurrent consumer emptying the queue cannot turn this into a panic.
for {
    job, ok := jobQueue.TryPop()
    if !ok {
        break
    }
    fmt.Printf("Processing job %d: %s\n", job.ID, job.Task)
}
```

### K-Smallest Elements

```go
func kSmallest(nums []int, k int) []int {
    // Use max-heap to keep k smallest elements
    maxHeap := heap.NewHeap(func(a, b int) bool { return a > b })
    
    for _, num := range nums {
        if maxHeap.Len() < k {
            maxHeap.Push(num)
        } else if num < maxHeap.Peek() {
            maxHeap.Pop()
            maxHeap.Push(num)
        }
    }
    
    result := make([]int, 0, k)
    for maxHeap.Len() > 0 {
        result = append(result, maxHeap.Pop())
    }
    return result
}
```

## Testing

Run the test suite:

```bash
go test -v
```

The thread-safe heap is exercised concurrently, so run it under the race
detector as well:

```bash
go test -race
```

Run benchmarks:

```bash
go test -bench=. -benchmem
```

## Requirements

- Go 1.25 or later (see `go.mod`)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the APACHE 2.0 License - see the LICENSE file for details.

## Acknowledgments

- Inspired by Go's `container/heap` package
- Optimized based on real-world performance testing
- Thread-safety patterns from Go's sync package best practices