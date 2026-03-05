package priorityqueue

import (
	"math/rand"
	"sort"
	"testing"
)

func TestMinHeap(t *testing.T) {
	pq := New[int](0)
	for _, v := range []int{5, 3, 7, 1, 4, 2, 6} {
		pq.Push(v, v)
	}
	prev, _ := pq.Pop()
	for pq.Len() > 0 {
		cur, ok := pq.Pop()
		if !ok {
			t.Fatal("Pop returned false on non-empty queue")
		}
		if cur < prev {
			t.Fatalf("order violated: got %d after %d", cur, prev)
		}
		prev = cur
	}
}

func TestDecoupledPriority(t *testing.T) {
	type Email struct{ To string }

	pq := New[Email](0)
	pq.Push(Email{"low@example.com"},    10)
	pq.Push(Email{"high@example.com"},    1)
	pq.Push(Email{"medium@example.com"},  5)

	first, _ := pq.Pop()
	if first.To != "high@example.com" {
		t.Fatalf("expected high, got %q", first.To)
	}
}

func TestPeek(t *testing.T) {
	pq := New[string](0)
	pq.Push("ten", 10)
	pq.Push("one", 1)
	pq.Push("five", 5)

	got, ok := pq.Peek()
	if !ok || got != "one" {
		t.Fatalf("Peek() = %q, %v, want 'one', true", got, ok)
	}
	if pq.Len() != 3 {
		t.Fatal("Peek should not remove items")
	}
}

func TestPeekEmpty(t *testing.T) {
	pq := New[int](0)
	_, ok := pq.Peek()
	if ok {
		t.Fatal("expected false on empty queue")
	}
}

func TestPopEmpty(t *testing.T) {
	pq := New[int](0)
	_, ok := pq.Pop()
	if ok {
		t.Fatal("expected false on empty queue")
	}
}

func TestNewFromSlice(t *testing.T) {
	pq := NewFromSlice([]Entry[string]{
		{"nine", 9}, {"three", 3}, {"seven", 7}, {"one", 1}, {"five", 5},
	})
	want := []string{"one", "three", "five", "seven", "nine"}
	for _, w := range want {
		v, _ := pq.Pop()
		if v != w {
			t.Fatalf("got %q, want %q", v, w)
		}
	}
}

func TestClear(t *testing.T) {
	pq := New[int](8)
	for i := 0; i < 5; i++ {
		pq.Push(i, i)
	}
	pq.Clear()
	if pq.Len() != 0 {
		t.Fatalf("Clear: Len = %d, want 0", pq.Len())
	}
	pq.Push(42, 42)
	v, ok := pq.Pop()
	if !ok || v != 42 {
		t.Fatal("queue not usable after Clear")
	}
}

func TestSingleElement(t *testing.T) {
	pq := New[int](1)
	pq.Push(99, 1)
	if v, ok := pq.Peek(); !ok || v != 99 {
		t.Fatal("Peek on single element failed")
	}
	if v, ok := pq.Pop(); !ok || v != 99 {
		t.Fatal("Pop on single element failed")
	}
}

// ---------------------------------------------------------------------------
// Benchmarks
// ---------------------------------------------------------------------------

const benchN = 100_000

func BenchmarkPush(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		pq := New[int](benchN)
		for range benchN {
			v := rand.Int()
			pq.Push(v, v)
		}
	}
}

func BenchmarkPushPop(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		pq := New[int](benchN)
		for range benchN {
			v := rand.Int()
			pq.Push(v, v)
		}
		for pq.Len() > 0 {
			pq.Pop()
		}
	}
}

func BenchmarkNewFromSlice(b *testing.B) {
	src := make([]Entry[int], benchN)
	for i := range src {
		v := rand.Int()
		src[i] = Entry[int]{v, v}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		items := make([]Entry[int], benchN)
		copy(items, src)
		_ = NewFromSlice(items)
	}
}

func BenchmarkSortInts(b *testing.B) {
	src := make([]int, benchN)
	for i := range src {
		src[i] = rand.Int()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		items := make([]int, benchN)
		copy(items, src)
		sort.Ints(items)
	}
}
