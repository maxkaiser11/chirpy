package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
)

func (cfg *apiConfig) routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("/app/public/", cfg.middlewareMetricsInc(http.StripPrefix("/app/public", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /admin/metrics", cfg.displayCount)
	mux.HandleFunc("POST /admin/reset", cfg.reset)
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("POST /api/users", cfg.handlerCreateUser)
	mux.HandleFunc("POST /api/chirps", cfg.handlerChirps)
	mux.HandleFunc("GET /api/chirps", cfg.handlerGetChirps)
	mux.HandleFunc("GET /api/chirps/{id}", cfg.handlerGetChirpyByID)
	mux.HandleFunc("POST /api/login", cfg.handlerLogin)

	return mux
}

func (cfg *apiConfig) displayCount(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	html := fmt.Sprintf(`<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cfg.fileserverHits.Load())
	fmt.Fprint(w, html)
}

func (cfg *apiConfig) reset(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits = atomic.Int32{}
	if cfg.platform != "dev" {
		w.WriteHeader(http.StatusForbidden)
		return
	}
	if err := cfg.db.DeleteAllUsers(r.Context()); err != nil {
		fmt.Errorf("Failed to delete users: %w", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
}
