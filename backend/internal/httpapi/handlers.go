package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
)

type Store interface {
	Get() int
	Increment() int
}

func NewHandler(s Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/views", handleGetViews(s))
	mux.HandleFunc("POST /api/views", handlePostViews(s))
	return mux
}

// writeJSON menulis v sebagai body JSON dengan Content-Type yang sesuai.
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode json response: %v", err)
	}
}

func handleGetViews(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, viewResponse{Count: s.Get()})
	}
}

func handlePostViews(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, viewResponse{Count: s.Increment()})
	}
}

type viewResponse struct {
	Count int `json:"count"`
}
