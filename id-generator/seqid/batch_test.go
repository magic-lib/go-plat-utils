package seqid_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/magic-lib/go-plat-utils/id-generator/seqid"
)

// memStore 内存版 ID 存储
type memStore struct{ m sync.Map }

func (s *memStore) Get(_ context.Context, key string) (int64, error) {
	v, _ := s.m.Load(key)
	id, _ := v.(int64)
	return id, nil
}
func (s *memStore) Set(_ context.Context, key string, val int64, _ time.Duration) (bool, error) {
	s.m.Store(key, val)
	return true, nil
}

// memLocker 进程内锁
type memLocker struct{ mu sync.Mutex }

func (l *memLocker) Lock(context.Context) error   { l.mu.Lock(); return nil }
func (l *memLocker) UnLock(context.Context) error { l.mu.Unlock(); return nil }

// tokenLocker 模拟带 token 的锁：只有加锁的同一个实例才能解锁
type tokenLocker struct {
	locked bool
	stats  *lockStats
}

type lockStats struct {
	created, locks, badUnlocks int
}

func (l *tokenLocker) Lock(context.Context) error {
	l.locked = true
	l.stats.locks++
	return nil
}
func (l *tokenLocker) UnLock(context.Context) error {
	if !l.locked {
		l.stats.badUnlocks++
		return errors.New("unlock by another instance")
	}
	l.locked = false
	return nil
}

func TestIDGeneratorBatchAndLocker(t *testing.T) {
	stats := &lockStats{}
	gen, err := seqid.NewIDGenerator[int64](&seqid.IDGenerator[int64]{
		Namespace: "test",
		IdStore:   &memStore{},
		LockFunc: func(ns, key string) seqid.Locker {
			stats.created++
			return &tokenLocker{stats: stats}
		},
	})
	if err != nil {
		t.Fatalf("NewIDGenerator: %v", err)
	}
	if gen.BatchSize != 100 {
		t.Fatalf("默认 BatchSize = %d, want 100", gen.BatchSize)
	}
	for want := int64(1); want <= 250; want++ {
		got, err := gen.Generate("order")
		if err != nil || got != want {
			t.Fatalf("第 %d 次 Generate = %d, %v; want %d", want, got, err, want)
		}
	}
	// 250 个 id 只需取 3 批，每批加锁一次，且解锁都由加锁的同一实例完成
	if stats.locks != 3 || stats.badUnlocks != 0 || stats.created != 3 {
		t.Fatalf("加锁 %d 次、创建锁 %d 个、错误解锁 %d 次; want 3, 3, 0", stats.locks, stats.created, stats.badUnlocks)
	}
}

// 锁和存储都必须由调用方传入
func TestNewIDGeneratorRequired(t *testing.T) {
	lockFunc := func(ns, key string) seqid.Locker { return &memLocker{} }
	if _, err := seqid.NewIDGenerator[int64](&seqid.IDGenerator[int64]{Namespace: "test", LockFunc: lockFunc}); err == nil {
		t.Fatal("没传 IdStore 应报错")
	}
	if _, err := seqid.NewIDGenerator[int64](&seqid.IDGenerator[int64]{Namespace: "test", IdStore: &memStore{}}); err == nil {
		t.Fatal("没传 LockFunc 应报错")
	}
}
