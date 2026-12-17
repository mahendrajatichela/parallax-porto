package counter

import (
	"context"
	"sync"
)

// Counter menyimpan jumlah kunjungan dan aman dipakai banyak goroutine sekaligus.
type Counter struct {
	mu    sync.Mutex // gembok yang melindungi count
	count int
}

// Increment menambah count sebanyak 1 dan mengembalikan nilai barunya.
func (c *Counter) Increment(ctx context.Context) (int, error) {
	c.mu.Lock()         // ambil gembok; goroutine lain menunggu di sini
	defer c.mu.Unlock() // lepas gembok saat fungsi selesai
	c.count++
	return c.count, nil
}

// Get mengembalikan jumlah kunjungan saat ini tanpa mengubahnya.
func (c *Counter) Get(ctx context.Context) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count, nil
}
