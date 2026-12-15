package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mahendrajatichela/parallax-porto/backend/internal/counter"
)

// Semua test mengirim request lewat NewHandler (router lengkap), bukan
// memanggil handler langsung. Jadi typo path seperti "/api/vews" ikut ketahuan.

func TestPostViews(t *testing.T) {
	h := NewHandler(&counter.Counter{})

	// Tiga kali POST: count harus naik 1, 2, 3.
	for want := 1; want <= 3; want++ {
		rec := doRequest(h, http.MethodPost, "/api/views")

		if got := decodeCount(t, rec); got != want {
			t.Errorf("POST ke-%d: count = %d, want %d", want, got, want)
		}
	}
}

func TestGetViews(t *testing.T) {
	c := &counter.Counter{}
	c.Increment()
	c.Increment()
	h := NewHandler(c)

	// GET dua kali: angkanya harus tetap 2, karena GET hanya membaca.
	for i := 1; i <= 2; i++ {
		rec := doRequest(h, http.MethodGet, "/api/views")

		if got := decodeCount(t, rec); got != 2 {
			t.Errorf("GET ke-%d: count = %d, want 2", i, got)
		}
	}
}

func TestMethodNotAllowed(t *testing.T) {
	h := NewHandler(&counter.Counter{})

	rec := doRequest(h, http.MethodDelete, "/api/views")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}

func TestUnknownPath(t *testing.T) {
	h := NewHandler(&counter.Counter{})

	rec := doRequest(h, http.MethodGet, "/api/vews") // typo yang sengaja

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

// doRequest mengirim request palsu ke handler dan mengembalikan rekaman balasannya.
func doRequest(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, nil)
	h.ServeHTTP(rec, req)
	return rec
}

// decodeCount mengecek status dan Content-Type, lalu mengambil nilai count
// dari body JSON.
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
