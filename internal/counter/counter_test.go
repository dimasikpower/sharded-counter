package counter

import (
	"sync"
	"testing"
)

func TestShardedCounter(t *testing.T) {
	sc := New(8)
	const incr = 1000
	const goroutines = 10

	var wg sync.WaitGroup
	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < incr; j++ {
				sc.Inc(j % sc.ShardCount())
			}
		}()
	}

	wg.Wait()

	expected := int64(goroutines * incr)
	actual := sc.Value()
	if actual != expected {
		t.Errorf("Expected %d, got %d", expected, actual)
	}
}
