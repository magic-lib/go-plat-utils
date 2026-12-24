package seqid_test

import (
	"context"
	"fmt"
	id2 "github.com/magic-lib/go-plat-utils/id-generator/id"
	"github.com/magic-lib/go-plat-utils/id-generator/seqid"
	"sync"
	"testing"
)

func TestGeneratorBase32(t *testing.T) {
	aa := id2.GeneratorBase32()
	fmt.Println(aa)
	aa = id2.XId()
	fmt.Println(aa)
}

// 多个实例共用同一存储和锁并发取号，不能重复；存储 key 须与 cache.NsSet 的格式一致
func TestIDGenerator(t *testing.T) {
	store, locker := &memStore{}, &memLocker{}
	var seen sync.Map
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		gen, err := seqid.NewIDGenerator[int64](&seqid.IDGenerator[int64]{
			LockFunc:  func(ns, key string) seqid.Locker { return locker },
			IdStore:   store,
			Namespace: "new",
			BatchSize: 3,
		})
		if err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				id, err := gen.Generate("order")
				if err != nil {
					t.Error(err)
					return
				}
				if _, dup := seen.LoadOrStore(id, true); dup {
					t.Errorf("重复 id %d", id)
				}
			}
		}()
	}
	wg.Wait()
	if v, _ := store.Get(context.Background(), "{new}order"); v < 500 {
		t.Fatalf("存储 key {new}order 的值 = %d, want >= 500", v)
	}
}
