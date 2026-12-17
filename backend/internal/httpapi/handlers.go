package httpapi

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
)

type Store interface {
	Get(ctx context.Context) (int, error)
	Increment(ctx context.Context) (int, error)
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
		n, err := s.Get(r.Context())
		if err != nil {
			log.Printf("Get views : %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, viewResponse{Count: n})
	}
}

func handlePostViews(s Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n, err := s.Increment(r.Context())
		if err != nil {
			log.Printf("Post views : %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		writeJSON(w, viewResponse{Count: n})
	}
}

type viewResponse struct {
	Count int `json:"count"`
}
