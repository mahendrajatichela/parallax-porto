# Backend Go: Counter Pengunjung

Rencana belajar Go sambil membangun API counter pengunjung untuk portfolio ini.
Kerjakan satu langkah sampai lolos "Selesai kalau…", baru lanjut ke berikutnya.

## Gambaran akhir

```
Browser ──► Next.js (:3000) ──rewrite /api/*──► Go API (:8080) ──► SQLite (views.db)
```

- Kode ada di folder `backend/`, dengan `go.mod` sendiri.
- Pakai standard library (`net/http`, `encoding/json`, `database/sql`), tanpa framework.
- Library luar hanya dua: `modernc.org/sqlite` (driver SQLite tanpa CGO) dan `golang.org/x/time/rate` (rate limit).
- Next.js memanggil Go lewat `rewrites`, jadi tidak perlu CORS.

### Endpoint

| Method | Path | Respons |
|---|---|---|
| `GET` | `/api/views` | `{"count": 1234}` |
| `POST` | `/api/views` | tambah 1, balas `{"count": 1235}` |
| `GET` | `/healthz` | `ok` |

## Langkah

- [x] **0. Setup**: `go mod init`, `main.go` hello world
  - Belajar: module, package `main`, `go run`
  - Selesai kalau: `curl localhost:8080` membalas `hello`
- [x] **1. Endpoint JSON**: `GET /api/views` membalas angka tetap `0`
  - Belajar: `http.HandleFunc`, pola method (`"GET /api/views"`), struct + JSON tag, `json.NewEncoder`
  - Selesai kalau: `curl localhost:8080/api/views` membalas `{"count":0}`
- [x] **2. Counter di memori + POST**
  - Belajar: variabel bersama, race condition, `sync.Mutex`, test dengan `httptest`
  - Selesai kalau: `go test -race ./...` lulus; setelah 3× POST, count = 3
- [x] **3. Rapikan struktur**: `internal/counter`, `internal/httpapi`, config dari env (`PORT`, `DB_PATH`)
  - Belajar: package, interface `Store`, dependency injection, `os.Getenv`
  - Selesai kalau: perilaku sama seperti langkah 2, kodenya terpisah per tanggung jawab
- [x] **4. Simpan ke SQLite** supaya angka tidak hilang saat restart
  - Belajar: `database/sql`, buat tabel saat start, placeholder `?`, `UPDATE … RETURNING`, transaksi
  - Selesai kalau: setelah server di-restart, angkanya tetap
- [ ] **5. Pengamanan**
  - Belajar: timeout `http.Server`, graceful shutdown (`signal.NotifyContext`), `http.MaxBytesReader`, rate limit per IP, log `slog`, pesan error generik ke client
  - Selesai kalau: spam POST dibalas `429`; Ctrl+C mematikan server dengan rapi
- [ ] **6. Anti hitung ganda**
  - Belajar: hash IP + salt + tanggal (IP asli tidak disimpan), satu hitungan per pengunjung per hari
  - Selesai kalau: refresh berkali-kali tidak menambah angka
- [ ] **7. Sambungkan ke frontend**
  - `rewrites` di `next.config.js`, hook `useVisitorCount` (POST sekali per sesi lewat `sessionStorage`), tampilkan di UI
  - Selesai kalau: angka tampil; kalau server Go mati, counter disembunyikan dan halaman tidak error
- [ ] **8. (Nanti) Workflow & deploy**
  - Script dev, `air` untuk hot reload, Dockerfile, `govulncheck ./...`

## Keputusan yang masih terbuka

- **Tempat menampilkan counter**: usulan di footer (`VISITORS 001234`). Diputuskan sebelum langkah 7.
- **Tempat deploy**: SQLite butuh disk yang menetap (VPS, Fly.io, atau Railway dengan volume). Diputuskan sebelum langkah 8.

## Catatan

<!-- Tulis di sini hal yang kamu pelajari atau yang bikin bingung di tiap langkah. -->
