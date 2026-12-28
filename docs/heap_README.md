# Min-heap

`heap.MinHeap[T]` is a binary min-heap for any `cmp.Ordered` type. Each
call to `Pop` removes one occurrence of the smallest value. Floating-point
NaNs sort before other values, following `cmp.Less`.

```go
package main

import (
	"fmt"

	"github.com/architagr/golang_collections/heap"
)

func main() {
	h := heap.NewMinHeap[int]()
	for _, value := range []int{5, 2, 7, 2} {
		h.Push(value)
	}
	for !h.IsEmpty() {
		value, _ := h.Pop()
		fmt.Println(value) // 2, 2, 5, 7 on successive lines
	}
}
```

The zero value is also ready to use. Both `Peek` and `Pop` return the
zero value of `T` and `heap.ErrEmpty` when the heap is empty.

| Operation | Time |
| --- | --- |
| `Push` | O(log n) amortized |
| `Pop` | O(log n) |
| `Peek`, `Count`, `IsEmpty` | O(1) |
