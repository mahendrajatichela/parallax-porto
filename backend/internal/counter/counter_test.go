package counter

import (
	"sync"
	"testing"
)

func TestCounterConcurrentSafe(t *testing.T) {
	c := &Counter{}
	var wg sync.WaitGroup

	for range 1000 {
		wg.Go(func() {
			c.Increment() // jalankan 1000 goroutine bersamaan
		})
	}
	wg.Wait() //Tunggu semua selesai

	if got := c.Get(); got != 1000 {
		t.Errorf("count = %d, want 1000", got)
	}
}
