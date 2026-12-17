package sqlitestore

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
)

// openTemp membuka database baru di folder sementara milik test.
// Folder itu otomatis dihapus Go setelah test selesai, jadi views.db
// milikmu tidak pernah tersentuh.
func openTemp(t *testing.T) (*Store, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "views.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return s, path
}

func TestNewDatabaseStartsAtZero(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()

	n, err := s.Get(context.Background())
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if n != 0 {
		t.Errorf("count = %d, want 0", n)
	}
}

func TestIncrementReturnsNewValue(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()
	ctx := context.Background()

	for want := 1; want <= 3; want++ {
		n, err := s.Increment(ctx)
		if err != nil {
			t.Fatalf("Increment: %v", err)
		}
		if n != want {
			t.Errorf("Increment ke-%d = %d, want %d", want, n, want)
		}
	}
}

// Inti langkah 4: angka harus tetap ada setelah database ditutup lalu dibuka lagi
// (sama seperti server di-restart).
func TestCountSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	s, path := openTemp(t)

	s.Increment(ctx)
	s.Increment(ctx)
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Buka lagi file yang sama. Open menjalankan CREATE TABLE dan INSERT OR IGNORE
	// lagi; keduanya tidak boleh menghapus atau mereset data lama.
	s2, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open ulang: %v", err)
	}
	defer s2.Close()

	n, err := s2.Get(ctx)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if n != 2 {
		t.Errorf("count setelah dibuka ulang = %d, want 2", n)
	}
}

// Banyak Increment bersamaan tidak boleh error ("database is locked")
// dan tidak boleh ada hitungan yang hilang.
func TestConcurrentIncrements(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()
	ctx := context.Background()

	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			if _, err := s.Increment(ctx); err != nil {
				t.Errorf("Increment: %v", err)
			}
		})
	}
	wg.Wait()

	n, err := s.Get(ctx)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if n != 200 {
		t.Errorf("count = %d, want 200", n)
	}
}

// Context yang sudah dibatalkan harus membuat query gagal, bukan tetap jalan.
func TestCanceledContext(t *testing.T) {
	s, _ := openTemp(t)
	defer s.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // batalkan sebelum dipakai, seperti pengunjung yang sudah menutup tab

	if _, err := s.Increment(ctx); err == nil {
		t.Error("Increment dengan context yang dibatalkan: err = nil, want error")
	}
}
