package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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
	c.Increment(context.Background())
	c.Increment(context.Background())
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

// failingStore adalah Store palsu yang selalu gagal, untuk mensimulasikan
// database yang rusak atau terkunci.
type failingStore struct{}

var errDatabaseDown = errors.New("disk I/O error at /secret/path/views.db")

func (failingStore) Get(ctx context.Context) (int, error)       { return 0, errDatabaseDown }
func (failingStore) Increment(ctx context.Context) (int, error) { return 0, errDatabaseDown }

func TestStoreErrorReturns500(t *testing.T) {
	h := NewHandler(failingStore{})

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		rec := doRequest(h, method, "/api/views")

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("%s status = %d, want %d", method, rec.Code, http.StatusInternalServerError)
		}

		body := rec.Body.String()
		// Detail error (misalnya path file) tidak boleh bocor ke client.
		if strings.Contains(body, "secret") {
			t.Errorf("%s body membocorkan detail error: %q", method, body)
		}
		// Tidak boleh ada JSON yang ikut terkirim setelah pesan error
		// (ini yang terjadi kalau "return" setelah http.Error lupa ditulis).
		if strings.Contains(body, "count") {
			t.Errorf("%s body masih berisi JSON setelah error: %q", method, body)
		}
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
