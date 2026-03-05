// Package priorityqueue provides a generic, heap-based priority queue.
// Items are ordered by an integer priority: lower value = higher priority.
// Zero per-item allocations; O(log n) Push/Pop, O(1) Peek.
package priorityqueue

type entry[T any] struct {
	item     T
	priority int
}

// PriorityQueue holds items of type T ordered by integer priority.
// Construct with New or NewFromSlice.
type PriorityQueue[T any] struct {
	data []entry[T]
}

// New creates an empty PriorityQueue.
// capacity is an optional size hint for the backing slice.
func New[T any](capacity int) *PriorityQueue[T] {
	return &PriorityQueue[T]{
		data: make([]entry[T], 0, capacity),
	}
}

// Entry is the public pair type used by NewFromSlice.
type Entry[T any] struct {
	Item     T
	Priority int
}

// NewFromSlice builds a PriorityQueue from a slice of Entry values in O(n)
// time using Floyd's heap construction algorithm.
func NewFromSlice[T any](items []Entry[T]) *PriorityQueue[T] {
	data := make([]entry[T], len(items))
	for i, e := range items {
		data[i] = entry[T]{e.Item, e.Priority}
	}
	pq := &PriorityQueue[T]{data: data}
	for i := len(data)/2 - 1; i >= 0; i-- {
		pq.down(i, len(data))
	}
	return pq
}

// Push adds item with the given priority in O(log n).
// Lower priority value = served first.
func (pq *PriorityQueue[T]) Push(item T, priority int) {
	pq.data = append(pq.data, entry[T]{item, priority})
	pq.up(len(pq.data) - 1)
}

// Pop removes and returns the highest-priority item in O(log n).
// Returns the zero value of T and false if the queue is empty.
func (pq *PriorityQueue[T]) Pop() (T, bool) {
	if len(pq.data) == 0 {
		var zero T
		return zero, false
	}
	n := len(pq.data) - 1
	pq.data[0], pq.data[n] = pq.data[n], pq.data[0]
	pq.down(0, n)
	item := pq.data[n].item
	var zero entry[T]
	pq.data[n] = zero // release GC references
	pq.data = pq.data[:n]
	return item, true
}

// Peek returns the highest-priority item without removing it in O(1).
// Returns the zero value of T and false if the queue is empty.
func (pq *PriorityQueue[T]) Peek() (T, bool) {
	if len(pq.data) == 0 {
		var zero T
		return zero, false
	}
	return pq.data[0].item, true
}

// Len returns the number of items currently in the queue.
func (pq *PriorityQueue[T]) Len() int {
	return len(pq.data)
}

// Clear removes all items while retaining the underlying capacity.
func (pq *PriorityQueue[T]) Clear() {
	var zero entry[T]
	for i := range pq.data {
		pq.data[i] = zero // release GC references
	}
	pq.data = pq.data[:0]
}

// ---------------------------------------------------------------------------
// Internal heap operations
// ---------------------------------------------------------------------------

func (pq *PriorityQueue[T]) up(i int) {
	data := pq.data
	for i > 0 {
		parent := (i - 1) / 2
		if data[i].priority >= data[parent].priority {
			break
		}
		data[i], data[parent] = data[parent], data[i]
		i = parent
	}
}

func (pq *PriorityQueue[T]) down(i, n int) {
	data := pq.data
	for {
		left := 2*i + 1
		if left >= n {
			break
		}
		best := left
		if right := left + 1; right < n && data[right].priority < data[left].priority {
			best = right
		}
		if data[best].priority >= data[i].priority {
			break
		}
		data[i], data[best] = data[best], data[i]
		i = best
	}
}
