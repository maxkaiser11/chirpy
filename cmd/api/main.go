package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/maxkaiser11/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	platform       string
	jwt_secret     string
	polkaKey       string
}

func main() {
	godotenv.Load()

	dbUrl := os.Getenv("DB_URL")
	jwt_secret := os.Getenv("JWT_SECRET")
	platform := os.Getenv("PLATFORM")
	polkaKey := os.Getenv("POLKA_KEY")

	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatalf("Error opening postgres database: %v", err)
	}

	dbQueries := database.New(db)

	apiCfg := &apiConfig{
		db:         dbQueries,
		platform:   platform,
		jwt_secret: jwt_secret,
		polkaKey:   polkaKey,
	}

	mux := apiCfg.routes()

	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	log.Fatal(srv.ListenAndServe())
}
