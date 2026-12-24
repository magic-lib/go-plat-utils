package goroutines_test

import (
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/magic-lib/go-plat-utils/goroutines"
)

// 超过一个分组时，回调的下标必须是整个列表的下标
func TestAsyncForEachWhileIndex(t *testing.T) {
	list := make([]int, 1234)
	for i := range list {
		list[i] = i
	}
	got := make([]int64, len(list))
	complete, err := goroutines.AsyncForEachWhile(list, func(v, index int) (bool, error) {
		if v != index {
			t.Errorf("元素 %d 的下标 = %d", v, index)
		}
		atomic.AddInt64(&got[index], 1)
		return true, nil
	})
	if !complete || err != nil {
		t.Fatalf("complete=%v err=%v", complete, err)
	}
	for i, n := range got {
		if n != 1 {
			t.Fatalf("下标 %d 执行了 %d 次", i, n)
		}
	}
}

// 某个元素 panic 时其余元素照常执行，并立即返回错误，而不是等到超时
func TestAsyncForEachWhilePanic(t *testing.T) {
	var num int64
	start := time.Now()
	complete, err := goroutines.AsyncForEachWhile(make([]int, 25), func(_, index int) (bool, error) {
		if index == 3 {
			panic("test")
		}
		atomic.AddInt64(&num, 1)
		return true, nil
	}, goroutines.AsyncForEachWhileOptions{TotalTimeout: 10 * time.Second})
	if complete || err == nil || num != 24 {
		t.Fatalf("complete=%v err=%v 执行=%d; want false, 非空, 24", complete, err, num)
	}
	if cost := time.Since(start); cost > 5*time.Second {
		t.Fatalf("耗时 %v，不应等到超时", cost)
	}
}

// 等待期间不能空转占用 CPU；超时要按时返回
func TestAsyncForEachWhileTimeoutNoSpin(t *testing.T) {
	cpu := func() time.Duration {
		var u syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &u)
		return time.Duration(u.Utime.Nano())
	}
	release := make(chan struct{})
	defer close(release)
	begin := cpu()
	complete, err := goroutines.AsyncForEachWhile([]int{1}, func(_, _ int) (bool, error) {
		<-release
		return true, nil
	}, goroutines.AsyncForEachWhileOptions{TotalTimeout: 500 * time.Millisecond})
	if complete || err == nil {
		t.Fatalf("complete=%v err=%v; want false, 超时错误", complete, err)
	}
	if used := cpu() - begin; used > 250*time.Millisecond {
		t.Fatalf("等待 500ms 占用 CPU %v", used)
	}
}
