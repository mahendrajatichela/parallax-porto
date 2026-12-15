package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
)

type counter struct {
	mu    sync.Mutex // gembok yang melindungi count
	count int
}

// Increment menambah count sebanyak 1 dan mengembalikan nilai barunya.
func (c *counter) Increment() int {
	c.mu.Lock()         // ambil gembok; goroutine lain menunggu di sini
	defer c.mu.Unlock() // lepas gembok saat fungsi selesai
	c.count++
	return c.count
}

func (c *counter) Get() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func handleGetViews(c *counter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(viewResponse{Count: c.Get()}); err != nil {
			log.Printf("encode views response: %v", err)
		}
	}
}

func handlePostViews(c *counter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(viewResponse{Count: c.Increment()}); err != nil {
			log.Printf("encode views response: %v", err)
		}
	}
}

type viewResponse struct {
	Count int `json:"count"`
}

func main() {
	c := &counter{}

	http.HandleFunc("GET /api/views", handleGetViews(c))
	http.HandleFunc("POST /api/views", handlePostViews(c))

	log.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
