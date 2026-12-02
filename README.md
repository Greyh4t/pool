# pool
一个类似python gevent.Pool的协程池

## Example

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/greyh4t/pool/v2"
)

func work(_ context.Context, n int) string {
	fmt.Println(n)
	time.Sleep(time.Second)
	return fmt.Sprintf("result:%v", n)
}

func example1(ctx context.Context) {
	p := pool.New(2)
	taskCount := 10

	var jobs []*pool.Future[string]
	for i := 0; i < taskCount; i++ {
		job := p.Spawn(ctx, work, i)
		jobs = append(jobs, job)
	}

	// job.Get会自动等待任务结束
	for _, job := range jobs {
		result := job.Get()
		fmt.Println(result)
	}
}

func example2(ctx context.Context) {
	p := pool.New(2)
	taskCount := 10

	var jobs []*pool.Future[string]
	for i := 0; i < taskCount; i++ {
		job := p.Spawn(ctx, work, i)
		jobs = append(jobs, job)
	}

	// 如果不需要获取结果，可以直接调用JoinAll等待任务结束
	pool.JoinAll(jobs)
}

func example3(ctx context.Context) {
	p := pool.New(2)
	args := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	// 调用Map直接获取所有参数的执行结果
	result := p.Map(ctx, work, args)

	fmt.Println(result)
}

func main() {
	ctx := context.Background()
	fmt.Println("<--example1-->")
	example1(ctx)
	fmt.Println("<--example2-->")
	example2(ctx)
	fmt.Println("<--example3-->")
	example3(ctx)
}
```

## Installation

需要 Go 1.27.0 或更高版本。正式发布前，在调用项目中使用本地依赖：

```sh
git clone --branch v2 https://github.com/Greyh4t/pool.git ../pool-v2
go mod edit '-replace=github.com/greyh4t/pool/v2=../pool-v2'
go get github.com/greyh4t/pool/v2@v2.0.0
```
