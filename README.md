# priorityqueue

A fast, generic, zero-allocation priority queue for Go — built on a hand-rolled binary heap that avoids the `any`-boxing overhead of `container/heap`.

Pass any item type and an `int` priority. Lower number = served first. That's it.

## Features

- **Generic** — holds any type `T`
- **Simple API** — just `Push(item, priority)`, no setup required
- **Zero per-item allocations** — `Push` and `Pop` allocate only when the backing slice grows
- **O(log n)** `Push` / `Pop`, **O(1)** `Peek`, **O(n)** `NewFromSlice` (Floyd's algorithm)
- **Safe** — `Pop` and `Peek` return `(T, bool)` instead of panicking on an empty queue

## Installation

```bash
go get github.com/cliffcolvin/priorityqueue
```

## Quick start

```go
import pq "github.com/cliffcolvin/priorityqueue"

q := pq.New[string](0)

q.Push("low priority task",    10)
q.Push("urgent task",           1)
q.Push("normal task",           5)

for q.Len() > 0 {
    item, _ := q.Pop()
    fmt.Println(item)
    // urgent task
    // normal task
    // low priority task
}
```

## Examples

### Any item type

```go
type Job struct {
    ID   int
    Name string
}

q := pq.New[Job](0)
q.Push(Job{1, "send report"},   10)
q.Push(Job{2, "deploy hotfix"},  1)
q.Push(Job{3, "write tests"},    5)

job, _ := q.Pop() // Job{2, "deploy hotfix"}
```

### Peek without consuming

```go
q := pq.New[string](0)
q.Push("hello", 1)

if top, ok := q.Peek(); ok {
    fmt.Println("next up:", top) // "hello"
}
fmt.Println("still in queue:", q.Len()) // 1
```

### Safe empty-queue handling

```go
q := pq.New[string](0)

if item, ok := q.Pop(); !ok {
    fmt.Println("queue was empty")
} else {
    fmt.Println(item)
}
```

### Building from an existing slice (O(n))

```go
items := []pq.Entry[string]{
    {"low",    10},
    {"urgent",  1},
    {"normal",  5},
}

q := pq.NewFromSlice(items)

item, _ := q.Pop() // "urgent"
```

### Pre-allocating capacity

When you know roughly how many items you'll push, pass a capacity hint to avoid repeated slice growth:

```go
q := pq.New[Job](1_000_000)
```

### Reusing a queue with Clear

`Clear` empties the queue while retaining the backing array:

```go
q := pq.New[Job](512)

for _, job := range batch1 {
    q.Push(job, job.Priority)
}
process(q)

q.Clear() // O(n), keeps capacity

for _, job := range batch2 {
    q.Push(job, job.Priority)
}
process(q)
```

## API reference

| Function | Complexity | Description |
|---|---|---|
| `New[T](capacity)` | O(1) | Create an empty queue with optional capacity hint |
| `NewFromSlice[T](entries)` | O(n) | Build a queue from a slice of `Entry[T]` |
| `Push(item, priority)` | O(log n) | Add an item; lower priority int = served first |
| `Pop() (T, bool)` | O(log n) | Remove and return the highest-priority item |
| `Peek() (T, bool)` | O(1) | Return the highest-priority item without removing it |
| `Len() int` | O(1) | Number of items in the queue |
| `Clear()` | O(n) | Remove all items, retain capacity |

## Benchmarks

Measured on an Intel Core Ultra 9 275HX, 100 000 items per operation:

```
BenchmarkPush-24           1926    1.78 ms/op    802 KB/op    1 alloc/op
BenchmarkPushPop-24         303   11.54 ms/op    802 KB/op    1 alloc/op
BenchmarkNewFromSlice-24   3957    0.90 ms/op    802 KB/op    2 allocs/op
```

The single allocation is the backing slice itself. There are **zero per-item allocations**.

## Why not `container/heap`?

`container/heap` requires implementing a five-method interface, passes every value through `any` (causing a heap allocation per push), and forces you to embed ordering logic inside your item type. This library needs none of that — just call `Push(item, priority)`.

## License

MIT
