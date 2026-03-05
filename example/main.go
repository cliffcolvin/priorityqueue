// Example: streaming task processor built on priorityqueue.
//
// Multiple producers push jobs onto a shared channel. A single scheduler
// goroutine owns the priority queue, drains the channel into it, and feeds
// a worker in priority order. This keeps the queue access single-threaded
// (no mutex needed) while still supporting concurrent producers.
//
//   producers ──▶ jobCh ──▶ scheduler (owns queue) ──▶ workCh ──▶ worker
package main

import (
	"fmt"
	"sync"
	"time"

	pq "github.com/cliffcolvin/priorityqueue"
)

type Job struct {
	ID          int
	Description string
}

// scheduler owns the priority queue. It reads incoming jobs from jobCh,
// queues them by priority, and forwards them to workCh in order.
// Closes workCh when jobCh is closed and the queue is drained.
func scheduler(jobCh <-chan pq.Entry[Job], workCh chan<- Job) {
	defer close(workCh)

	queue := pq.New[Job](64)

	for {
		if queue.Len() == 0 {
			// Queue is empty — block until a job arrives or the stream closes.
			entry, ok := <-jobCh
			if !ok {
				return // stream closed, nothing left to process
			}
			queue.Push(entry.Item, entry.Priority)
		}

		// Drain any jobs that are already waiting in the channel without blocking,
		// then send the highest-priority one to the worker.
		for {
			select {
			case entry, ok := <-jobCh:
				if !ok {
					// Channel closed — flush the remaining queue then exit.
					for queue.Len() > 0 {
						job, _ := queue.Pop()
						workCh <- job
					}
					return
				}
				queue.Push(entry.Item, entry.Priority)
			default:
				// Nothing waiting — send the best job we have now.
				job, _ := queue.Pop()
				workCh <- job
				goto outer
			}
		}
	outer:
	}
}

// worker processes jobs as they arrive on workCh.
func worker(workCh <-chan Job, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range workCh {
		fmt.Printf("  processing [id=%-3d] %s\n", job.ID, job.Description)
		time.Sleep(10 * time.Millisecond) // simulate work
	}
}

func main() {
	jobCh := make(chan pq.Entry[Job], 32)
	workCh := make(chan Job, 8)

	// Start the scheduler and worker.
	var wg sync.WaitGroup
	wg.Add(1)
	go scheduler(jobCh, workCh)
	go worker(workCh, &wg)

	// Simulate three concurrent producers streaming jobs with different priorities.
	producers := []struct {
		jobs []pq.Entry[Job]
	}{
		{jobs: []pq.Entry[Job]{
			{Item: Job{1, "send weekly newsletter"}, Priority: 10},
			{Item: Job{2, "generate monthly report"}, Priority: 8},
		}},
		{jobs: []pq.Entry[Job]{
			{Item: Job{3, "deploy hotfix to production"}, Priority: 1},
			{Item: Job{4, "restart failing service"}, Priority: 2},
		}},
		{jobs: []pq.Entry[Job]{
			{Item: Job{5, "run integration tests"}, Priority: 5},
			{Item: Job{6, "update dependencies"}, Priority: 7},
		}},
	}

	var producerWg sync.WaitGroup
	for _, p := range producers {
		producerWg.Add(1)
		go func(jobs []pq.Entry[Job]) {
			defer producerWg.Done()
			for _, j := range jobs {
				jobCh <- j
				time.Sleep(5 * time.Millisecond) // simulate arriving over time
			}
		}(p.jobs)
	}

	// Close jobCh once all producers are done.
	go func() {
		producerWg.Wait()
		close(jobCh)
	}()

	wg.Wait()
	fmt.Println("all jobs processed")
}
