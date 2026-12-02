package pool

import (
	"context"
	"sync"
)

// Future holds the result of a task submitted with Spawn.
type Future[R any] struct {
	task  sync.WaitGroup
	value R
}

// Get waits for the task and returns its result. It can be called repeatedly.
func (f *Future[R]) Get() R {
	f.task.Wait()
	return f.value
}

// Spawn starts fn with input when a slot is available and returns its future.
func (p *Pool) Spawn[T, R any](ctx context.Context, fn func(context.Context, T) R, input T) *Future[R] {
	future := new(Future[R])
	p.start(&future.task, func() {
		future.value = fn(ctx, input)
	})
	return future
}

// JoinAll waits for every task in jobs to finish.
func JoinAll[R any](jobs []*Future[R]) {
	for _, job := range jobs {
		job.task.Wait()
	}
}
