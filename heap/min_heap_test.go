package heap_test

import (
	"errors"
	"math"
	"testing"

	"github.com/architagr/golang_collections/heap"
)

func TestMinHeap(t *testing.T) {
	h := heap.NewMinHeap[int]()
	for _, v := range []int{8, 2, 5, 2, -1, 7, 4} {
		h.Push(v)
	}
	sorted := []int{-1, 2, 2, 4, 5, 7, 8}
	for i, want := range sorted {
		if got, err := h.Peek(); err != nil || got != want {
			t.Fatalf("Peek() = %d, %v, want %d, nil", got, err, want)
		}
		if h.IsEmpty() || h.Count() != len(sorted)-i {
			t.Fatalf("expected %d elements after Peek, got %d", len(sorted)-i, h.Count())
		}
		if got, err := h.Pop(); err != nil || got != want {
			t.Fatalf("Pop() = %d, %v, want %d, nil", got, err, want)
		}
	}
	if !h.IsEmpty() || h.Count() != 0 {
		t.Fatal("heap should be empty after the last pop")
	}
}

func TestMinHeapZeroValueAndReuse(t *testing.T) {
	var h heap.MinHeap[string]
	if v, err := h.Peek(); v != "" || !errors.Is(err, heap.ErrEmpty) {
		t.Fatalf("empty Peek() = %q, %v", v, err)
	}
	if v, err := h.Pop(); v != "" || !errors.Is(err, heap.ErrEmpty) {
		t.Fatalf("empty Pop() = %q, %v", v, err)
	}
	h.Push("b")
	h.Push("a")
	if v, err := h.Pop(); v != "a" || err != nil {
		t.Fatalf("Pop() = %q, %v, want a, nil", v, err)
	}
	h.Push("c")
	for _, want := range []string{"b", "c"} {
		if v, err := h.Pop(); v != want || err != nil {
			t.Fatalf("Pop() = %q, %v, want %q, nil", v, err, want)
		}
	}
	h.Push("new")
	if v, err := h.Pop(); v != "new" || err != nil {
		t.Fatalf("Pop() after reuse = %q, %v", v, err)
	}
}

func TestMinHeapNaN(t *testing.T) {
	h := heap.NewMinHeap[float64]()
	h.Push(1)
	h.Push(math.NaN())
	if v, err := h.Pop(); !math.IsNaN(v) || err != nil {
		t.Fatalf("Pop() = %v, %v, want NaN, nil", v, err)
	}
}
