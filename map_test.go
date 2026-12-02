package pool_test

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/greyh4t/pool/v2"
)

func intString(_ context.Context, n int) string { return strconv.Itoa(n) }

func upperString(_ context.Context, s string) string { return strings.ToUpper(s) }

func ExamplePool_Map() {
	ctx := context.Background()
	p := pool.New(2)
	fmt.Println(p.Map(ctx, intString, []int{3, 1, 2}))
	fmt.Println(p.Map(ctx, upperString, []string{"go", "pool"}))
	// Output:
	// [3 1 2]
	// [GO POOL]
}

func TestMapSharesConcurrencyLimit(t *testing.T) {
	ctx := t.Context()
	p := pool.New(2)
	var active, peak atomic.Int32
	work := func(taskCtx context.Context, n int) int {
		if taskCtx != ctx {
			t.Error("Map did not forward the original context")
		}
		current := active.Add(1)
		for previous := peak.Load(); current > previous; previous = peak.Load() {
			if peak.CompareAndSwap(previous, current) {
				break
			}
		}
		defer active.Add(-1)
		time.Sleep(time.Millisecond)
		return n * n
	}

	var stringsResult []string
	var batch sync.WaitGroup
	batch.Go(func() {
		stringsResult = p.Map(ctx, func(ctx context.Context, s string) string {
			return strconv.Itoa(work(ctx, len(s)))
		}, []string{"abc", "a", "ab"})
	})
	intsResult := p.Map(ctx, work, []int{4, 2, 3, 1})
	batch.Wait()

	if got := peak.Load(); got > 2 {
		t.Errorf("peak concurrency = %d, want at most 2", got)
	}
	if !slices.Equal(intsResult, []int{16, 4, 9, 1}) {
		t.Errorf("integer results = %v", intsResult)
	}
	if !slices.Equal(stringsResult, []string{"9", "1", "4"}) {
		t.Errorf("string results = %v", stringsResult)
	}
	if got := p.Map(ctx, intString, []int(nil)); len(got) != 0 {
		t.Errorf("empty batch returned %v", got)
	}
}
