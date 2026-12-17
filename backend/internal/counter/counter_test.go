package counter

import (
	"context"
	"sync"
	"testing"
)

func TestCounterConcurrentSafe(t *testing.T) {
	c := &Counter{}
	var wg sync.WaitGroup
	ctx := context.Background()

	for range 1000 {
		wg.Go(func() {
			c.Increment(ctx) // jalankan 1000 goroutine bersamaan
		})
	}
	wg.Wait() //Tunggu semua selesai

	if got, _ := c.Get(context.Background()); got != 1000 {
		t.Errorf("count = %d, want 1000", got)
	}
}
