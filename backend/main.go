package main

import (
	"log"
	"net/http"
	"os"

	"github.com/mahendrajatichela/parallax-porto/backend/internal/counter"
	"github.com/mahendrajatichela/parallax-porto/backend/internal/httpapi"
)

func main() {
	// 1. Baca port dari environment variable PORT, default 8080.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 2. Buat counter (tempat menyimpan jumlah kunjungan).
	c := &counter.Counter{}

	// 3. Buat router berisi semua route API, pakai counter tadi sebagai Store.
	h := httpapi.NewHandler(c)

	// 4. Nyalakan server dengan router itu.
	addr := ":" + port
	log.Printf("server running on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, h))
}
