package sim

import (
	"context"
	"sync"
)

// Pool is a bounded worker pool that processes BidderTask items.
type Pool struct {
	jobs        chan BidderTask
	workerCount int
	wg          sync.WaitGroup
}

// NewPool creates a Pool with a buffered jobs channel and the given worker count.
func NewPool(workerCount int) *Pool {
	if workerCount < 1 {
		workerCount = 1
	}
	// Buffer enough slots to hold all tasks from a full run (40 auctions × 100
	// bidders = 4000) so Submit never blocks while tasks are in flight.
	bufSize := workerCount * 20
	if bufSize < 4096 {
		bufSize = 4096
	}
	return &Pool{
		jobs:        make(chan BidderTask, bufSize),
		workerCount: workerCount,
	}
}

// Start launches workerCount goroutines. Workers drain the jobs channel until
// it is closed. They also respond to ctx cancellation.
func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.workerCount; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			for {
				select {
				case task, ok := <-p.jobs:
					if !ok {
						return
					}
					ExecuteBidder(task)
				case <-ctx.Done():
					// Drain remaining tasks (respecting their own contexts) so
					// we don't leave callers blocked on Submit.
					for {
						select {
						case task, ok := <-p.jobs:
							if !ok {
								return
							}
							ExecuteBidder(task)
						default:
							return
						}
					}
				}
			}
		}()
	}
}

// Submit enqueues a task. If the jobs channel is full and the task's context is
// already done, the task is dropped rather than blocking indefinitely.
func (p *Pool) Submit(task BidderTask) {
	select {
	case p.jobs <- task:
		// Fast path: slot available.
	default:
		// Channel full – check the auction context before blocking.
		select {
		case <-task.Ctx.Done():
			// Auction timed out; drop the task.
		case p.jobs <- task:
		}
	}
}

// Close signals that no more tasks will be submitted. Must be called exactly
// once before Wait.
func (p *Pool) Close() {
	close(p.jobs)
}

// Wait blocks until all worker goroutines have exited.
func (p *Pool) Wait() {
	p.wg.Wait()
}
