package pool_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	"github.com/greyh4t/pool/v2"
)

func ExamplePool_Spawn() {
	ctx := context.Background()
	p := pool.New(2)
	number := p.Spawn(ctx, intString, 42)
	word := p.Spawn(ctx, upperString, "pool")
	fmt.Println(number.Get(), word.Get())
	// Output: 42 POOL
}

func TestSpawnSharesMapLimit(t *testing.T) {
	ctx := t.Context()
	p := pool.New(1)

	release := make(chan struct{})
	first := p.Spawn(ctx, func(taskCtx context.Context, n int) int {
		if taskCtx != ctx {
			t.Error("Spawn did not forward the original context")
		}
		<-release
		return n * n
	}, 4)

	mapped := make(chan []string, 1)
	go func() {
		mapped <- p.Map(ctx, func(_ context.Context, n int) string {
			select {
			case <-release:
			default:
				t.Error("Map started while Spawn held the only slot")
			}
			return strconv.Itoa(n)
		}, []int{7})
	}()

	close(release)
	if got := first.Get(); got != 16 || first.Get() != got {
		t.Errorf("unexpected future result: %d", got)
	}
	if got := <-mapped; len(got) != 1 || got[0] != "7" {
		t.Errorf("unexpected Map result: %v", got)
	}
	next := p.Spawn(ctx, intString, 5)
	if got := next.Get(); got != "5" {
		t.Errorf("unexpected result after reusing the pool: %q", got)
	}
}

func ExampleJoinAll() {
	ctx := context.Background()
	p := pool.New(2)
	jobs := []*pool.Future[string]{
		p.Spawn(ctx, intString, 42),
		p.Spawn(ctx, upperString, "pool"),
	}
	pool.JoinAll(jobs)
	fmt.Println(jobs[0].Get(), jobs[1].Get())
	// Output: 42 POOL
}
