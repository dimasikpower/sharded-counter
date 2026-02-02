package counter

import (
	"sync/atomic"
)

const CacheLineSize = 64

// PaddedCounter — приватная структура с выравниванием.
type PaddedCounter struct {
	_   [CacheLineSize - 8]byte
	val atomic.Int64
}

// ShardedCounter — потокобезопасный счётчик с шардингом.
type ShardedCounter struct {
	shards []PaddedCounter
}

// New создаёт новый счётчик с указанным числом шардов.
func New(shards int) *ShardedCounter {
	return &ShardedCounter{
		shards: make([]PaddedCounter, shards),
	}
}

// Inc инкрементирует один из шардов (выбирается внешним кодом).
func (sc *ShardedCounter) Inc(shardIndex int) {
	sc.shards[shardIndex].val.Add(1)
}

// Value возвращает общую сумму по всем шардам.
func (sc *ShardedCounter) Value() int64 {
	var total int64
	for i := range sc.shards {
		total += sc.shards[i].val.Load()
	}
	return total
}

// ShardCount возвращает количество шардов (для распределения).
func (sc *ShardedCounter) ShardCount() int {
	return len(sc.shards)
}
