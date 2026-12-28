// Package heap provides a generic binary min-heap.
package heap

import (
	"cmp"
	"errors"
)

// ErrEmpty is returned by Peek and Pop on an empty heap.
var ErrEmpty = errors.New("heap is empty")

// MinHeap stores values in cmp.Less order, with the smallest at the root.
// Its zero value is an empty heap. A MinHeap must not be copied after first use.
type MinHeap[T cmp.Ordered] struct {
	values []T
}

// NewMinHeap returns an empty min-heap.
func NewMinHeap[T cmp.Ordered]() *MinHeap[T] {
	return &MinHeap[T]{}
}

// Count returns the number of values, including duplicates.
func (h *MinHeap[T]) Count() int {
	return len(h.values)
}

// IsEmpty reports whether the heap contains no values.
func (h *MinHeap[T]) IsEmpty() bool {
	return len(h.values) == 0
}

// Push inserts value and moves it up until its parent is no larger.
func (h *MinHeap[T]) Push(value T) {
	i := len(h.values)
	h.values = append(h.values, value)
	for i > 0 {
		parent := (i - 1) / 2
		if !cmp.Less(h.values[i], h.values[parent]) {
			break
		}
		h.values[i], h.values[parent] = h.values[parent], h.values[i]
		i = parent
	}
}

// Peek returns the smallest value without removing it, or ErrEmpty.
func (h *MinHeap[T]) Peek() (T, error) {
	if h.IsEmpty() {
		var zero T
		return zero, ErrEmpty
	}
	return h.values[0], nil
}

// Pop removes and returns the smallest value, or returns ErrEmpty.
func (h *MinHeap[T]) Pop() (T, error) {
	minimum, err := h.Peek()
	if err != nil {
		return minimum, err
	}

	last := len(h.values) - 1
	h.values[0] = h.values[last]
	clear(h.values[last:])
	h.values = h.values[:last]

	// Move the replacement down through the smaller child at each level.
	for i := 0; i < len(h.values)/2; {
		child := 2*i + 1
		if right := child + 1; right < len(h.values) && cmp.Less(h.values[right], h.values[child]) {
			child = right
		}
		if !cmp.Less(h.values[child], h.values[i]) {
			break
		}
		h.values[i], h.values[child] = h.values[child], h.values[i]
		i = child
	}
	return minimum, nil
}
