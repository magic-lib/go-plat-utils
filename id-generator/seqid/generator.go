package seqid

import (
	"context"
	"fmt"
	"github.com/orcaman/concurrent-map/v2"
	"golang.org/x/exp/constraints"
	"sync"
	"time"
)

// Locker 分布式锁，go-plat-locker 的 lock.Locker 可直接传入。
// 在本包定义而不引用 go-plat-locker、go-plat-cache：它们依赖 go-plat-utils，引用会形成循环依赖
type Locker interface {
	Lock(ctx context.Context) error
	UnLock(ctx context.Context) error
}

// Store ID 存储，go-plat-cache 的 cache.CommCache 可直接传入；key 不存在时 Get 返回零值且 error 为 nil
type Store[T constraints.Integer] interface {
	Get(ctx context.Context, key string) (T, error)
	Set(ctx context.Context, key string, val T, timeout time.Duration) (bool, error)
}

// IDGenerator 基于MySQL的分布式ID生成器
type IDGenerator[T constraints.Integer] struct {
	LockFunc     func(ns, key string) Locker   // 分布式锁，必填，动态获取，避免锁的颗粒度太大的问题，可以解决从IdStore里公共取数据的问题
	IdStore      Store[T]                      // 缓存的方法，必填
	Timeout      time.Duration                 // 缓存最长时间
	Namespace    string                        // 命名空间
	BatchSize    int                           // 批量获取ID的数量
	currentIDMap cmap.ConcurrentMap[string, T] // 当前ID
	maxIDMap     cmap.ConcurrentMap[string, T] // 已预取的最大ID
	mu           sync.Mutex                    // 本地锁
}

// NewIDGenerator 创建新的ID生成器实例
func NewIDGenerator[T constraints.Integer](idGen *IDGenerator[T]) (*IDGenerator[T], error) {
	if idGen == nil {
		idGen = new(IDGenerator[T])
	}
	if idGen.IdStore == nil {
		return nil, fmt.Errorf("ID存储不能为空")
	}
	if idGen.Namespace == "" {
		return nil, fmt.Errorf("命名空间不能为空,避免冲突覆盖")
	}
	if idGen.LockFunc == nil {
		return nil, fmt.Errorf("分布式锁不能为空，避免多实例发出重复ID")
	}

	if idGen.BatchSize <= 0 { // 默认批量预取 100 个，避免每次取号都加分布式锁并读写一次缓存
		idGen.BatchSize = 100
	}
	if idGen.Timeout <= 0 {
		idGen.Timeout = 7 * 24 * time.Hour //默认7天
	}
	idGen.currentIDMap = cmap.New[T]()
	idGen.maxIDMap = cmap.New[T]()

	return idGen, nil
}

// SetStartId 设置起始ID
func (g *IDGenerator[T]) SetStartId(key string, startId T) {
	var zero T
	if startId <= zero {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()

	// 只往大调：原来已有值 >= startId 时也会落到兜底分支被覆盖成更小的 startId，导致已发过的 ID 再次发出
	if currId, ok := g.currentIDMap.Get(key); !ok || currId < startId {
		g.currentIDMap.Set(key, startId)
	}
	if maxId, ok := g.maxIDMap.Get(key); !ok || maxId < startId {
		g.maxIDMap.Set(key, startId)
	}
}

// Generate 获取下一个ID
func (g *IDGenerator[T]) Generate(key string) (T, error) {
	//本地加锁
	g.mu.Lock()
	defer g.mu.Unlock()
	var zero T

	var currMaxID T
	if g.currentIDMap.Has(key) {
		if currId, ok1 := g.currentIDMap.Get(key); ok1 {
			//fmt.Println("id has key", keyPrefix, currId)
			if currId > zero {
				currMaxID = currId
			}
			if maxId, ok2 := g.maxIDMap.Get(key); ok2 {
				//fmt.Println("id has key maxId", keyPrefix, currId, maxId)
				if currId <= maxId {
					g.currentIDMap.Set(key, currId+1)
					//fmt.Println("cache currId:", currId)
					return currId, nil
				}
				if maxId > 0 {
					currMaxID = maxId + 1
				}
			}
		}
	}

	//需要从缓存中获取
	//fmt.Println("currMaxID:", currMaxID)
	startId, endId, err := g.fetchBatchFromCache(key, currMaxID)
	if err != nil {
		return 0, err
	}
	g.currentIDMap.Set(key, startId+1)
	g.maxIDMap.Set(key, endId)
	//fmt.Println("new currId:", startId, endId)
	return startId, nil
}

// fetchBatchFromDB 从数据库获取一批ID, currId 是当前最大值
func (g *IDGenerator[T]) fetchBatchFromCache(key string, currMaxId T) (T, T, error) {
	//fmt.Println("fetchBatchFromCache:", currMaxId)

	ctx := context.Background()

	// 使用分布式锁
	// 加锁与解锁必须是同一个 Locker 实例：两次调用 LockFunc 得到不同实例，带 token 的锁实现会解锁失败
	if g.LockFunc != nil {
		locker := g.LockFunc(g.Namespace, key)
		if err := locker.Lock(ctx); err != nil {
			return 0, 0, err
		}
		defer func() {
			_ = locker.UnLock(ctx)
		}()
	}

	// 与 go-plat-cache 的 cache.NsSet 保持相同的 key 格式，保证已有序号继续可用
	storeKey := fmt.Sprintf("{%s}%s", g.Namespace, key)
	curDataId, err := g.IdStore.Get(ctx, storeKey)
	if err != nil {
		return 0, 0, err
	}

	//表名数据与缓存不同步了，则用最大的值为准
	if currMaxId > curDataId {
		curDataId = currMaxId
	} else {
		curDataId = curDataId + 1 //取下一个数
	}
	//fmt.Println("curDataId:", curDataId, currMaxId)

	//表明开始第一个，从1开始
	endDataId := curDataId + T(g.BatchSize) - 1
	_, err = g.IdStore.Set(ctx, storeKey, endDataId, g.Timeout)
	if err != nil {
		return 0, 0, err
	}
	return curDataId, endDataId, nil
}
