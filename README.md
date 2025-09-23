# Generic Type-Safe Heap for Go

A high-performance, generic heap implementation that provides type safety, thread safety options, and compatibility with Go's standard library `container/heap` interface.

## Features

- **Type Safety**: Generic implementation using Go 1.18+ generics - no more `interface{}` or type assertions
- **Flexible Ordering**: Support for both min-heap and max-heap through custom comparison functions
- **Thread Safety**: Optional thread-safe version with optimized read operations
- **Standard Library Compatibility**: Wrapper for seamless integration with `container/heap`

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

#### Methods
- `Push(item T)` - Add an element (O(log n))
- `Pop() T` - Remove and return the root element (O(log n))
- `Peek() T` - Return the root element without removing it (O(1))
- `Len() int` - Return the number of elements (O(1))

### Thread-Safe Heap (`heap.ThreadSafeHeap[T]`)

All methods from `Heap[T]` plus:

#### Constructor
- `NewThreadSafeHeap[T](lessFunc func(T, T) bool) *ThreadSafeHeap[T]`
- `WrapHeapThreadSafe[T](h *Heap[T]) *ThreadSafeHeap[T]`

#### Additional Methods
- `IsEmpty() bool` - Check if heap is empty (lock-free)
- `TryPop() (T, bool)` - Safe pop that won't panic on empty heap
- `TryPeek() (T, bool)` - Safe peek that won't panic on empty heap
- `WithLock(fn func(*Heap[T]))` - Execute function with exclusive access
- `WithRLock(fn func(*Heap[T]))` - Execute function with read-only access

### Standard Library Compatibility (`heap.HeapWrapper[T]`)

#### Constructor
- `NewHeapWrapper[T](lessFunc func(T, T) bool) *HeapWrapper[T]`
- `WrapHeap[T](h *Heap[T]) *HeapWrapper[T]`

#### Usage with `container/heap`
```go
import "container/heap"

hw := heap.NewHeapWrapper(func(a, b int) bool { return a < b })

// Use standard library functions
heap.Push(hw, 42)
min := heap.Pop(hw).(int)

// Or use embedded heap methods (faster)
hw.Heap.Push(42)
min := hw.Heap.Pop()
```

## Performance

### Benchmarks (Intel i9-9980HK @ 2.40GHz)

| Operation | Regular Heap | Thread-Safe Heap | HeapWrapper (Embedded) | HeapWrapper (StdLib) |
|-----------|--------------|-------------------|------------------------|----------------------|
| Push      | 14.50 ns/op  | 34.13 ns/op       | 71.05 ns/op           | 137.3 ns/op          |
| Pop       | 136.7 ns/op  | 148.5 ns/op       | Similar to Regular    | Similar to Regular   |
| Read Ops  | 0.5 ns/op    | 13.50 ns/op       | 0.5 ns/op             | 0.5 ns/op            |

### Performance Guidelines

1. **Single-threaded applications**: Use `Heap[T]` for best performance
2. **Multi-threaded applications**: Use `ThreadSafeHeap[T]` (reasonable overhead)
3. **Standard library integration**: Use `HeapWrapper[T]` with embedded methods
4. **Avoid**: `HeapWrapper[T]` with standard library functions (significant overhead)

## Thread Safety

The `ThreadSafeHeap[T]` implementation uses optimized RWMutex with several performance enhancements:

- **Cached Length**: `Len()` and `IsEmpty()` operations are lock-free
- **Read-Write Locks**: Multiple concurrent readers, exclusive writers
- **Optimized for Read-Heavy Workloads**: Significant performance improvements for frequent size checks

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
    for {
        if val, ok := tsh.TryPop(); ok {
            fmt.Println("Processed:", val)
        }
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

// Process jobs in priority order
for !jobQueue.IsEmpty() {
    job := jobQueue.Pop()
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

Run benchmarks:

```bash
go test -bench=. -benchmem
```

## Requirements

- Go 1.18 or later (for generics support)

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the APACHE 2.0 License - see the LICENSE file for details.

## Acknowledgments

- Inspired by Go's `container/heap` package
- Optimized based on real-world performance testing
- Thread-safety patterns from Go's sync package best practices