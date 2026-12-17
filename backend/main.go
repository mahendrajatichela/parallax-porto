package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/mahendrajatichela/parallax-porto/backend/internal/httpapi"
	"github.com/mahendrajatichela/parallax-porto/backend/internal/sqlitestore"
)

func main() {
	// 1. Baca config dari environment variable: PORT (default 8080)
	//    dan DB_PATH (default views.db).
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "views.db"
	}

	// 2. Buka database SQLite (file dibuat otomatis kalau belum ada).
	store, err := sqlitestore.Open(context.Background(), dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer store.Close()

	// 3. Buat router berisi semua route API, pakai SQLite sebagai Store.
	h := httpapi.NewHandler(store)

	// 4. Nyalakan server dengan router itu.
	addr := ":" + port
	log.Printf("server running on http://localhost%s (db: %s)", addr, dbPath)
	log.Fatal(http.ListenAndServe(addr, h))
}
