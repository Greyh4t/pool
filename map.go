package pool

import (
	"context"
	"sync"
)

// Pool limits concurrent callback executions across Map and Spawn.
// Construct a Pool with New.
type Pool struct {
	slots chan struct{}
}

// New creates a pool with the given concurrency limit.
// It panics if workers is less than one.
func New(workers int) *Pool {
	if workers < 1 {
		panic("pool: workers must be positive")
	}
	return &Pool{slots: make(chan struct{}, workers)}
}

func (p *Pool) start(tasks *sync.WaitGroup, run func()) {
	p.slots <- struct{}{}
	tasks.Go(func() {
		run()
		<-p.slots
	})
}

// Map calls fn concurrently for each input and returns results in input order.
func (p *Pool) Map[T, R any](ctx context.Context, fn func(context.Context, T) R, inputs []T) []R {
	results := make([]R, len(inputs))
	var tasks sync.WaitGroup
	for i, input := range inputs {
		p.start(&tasks, func() {
			results[i] = fn(ctx, input)
		})
	}
	tasks.Wait()
	return results
}
