package goroutines

import (
	"sync"
	"testing"
)

// 多个协程同时首次获取上下文，初始化不能有数据竞争（配合 -race）
func TestGetContextInitRace(t *testing.T) {
	onceCache, ctxCache = sync.Once{}, nil
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _ = GetContext()
		}()
	}
	wg.Wait()
}
