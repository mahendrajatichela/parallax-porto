package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestCounterConCurrentSafe(t *testing.T) {
	c := &counter{}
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

func TestPostViews(t *testing.T) {
	c := &counter{}
	h := handlePostViews(c)

	// Tiga kali POST: count harus naik 1, 2, 3.
	for want := 1; want <= 3; want++ {
		rec := httptest.NewRecorder()                                  // perekam balasan
		req := httptest.NewRequest(http.MethodPost, "/api/views", nil) // request palsu, tanpa body
		h.ServeHTTP(rec, req)                                          // jalankan handler

		if got := decodeCount(t, rec); got != want {
			t.Errorf("POST ke-%d: count = %d, want %d", want, got, want)
		}
	}
}

func TestGetViews(t *testing.T) {
	c := &counter{}
	c.Increment()
	c.Increment()
	h := handleGetViews(c)

	// GET dua kali: angkanya harus tetap 2, karena GET hanya membaca.
	for i := 1; i <= 2; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/views", nil)
		h.ServeHTTP(rec, req)

		if got := decodeCount(t, rec); got != 2 {
			t.Errorf("GET ke-%d: count = %d, want 2", i, got)
		}
	}
}

// decodeCount mengecek status dan Content-Type, lalu mengambil nilai count
// dari body JSON. Dipakai bersama oleh test POST dan GET.
func decodeCount(t *testing.T, rec *httptest.ResponseRecorder) int {
	t.Helper() // kalau gagal, baris yang dilaporkan adalah baris di test pemanggil

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var resp viewResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	return resp.Count
}
