package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/maxkaiser11/chirpy/internal/auth"
	"github.com/maxkaiser11/chirpy/internal/database"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type User struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	user := User{}

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("Error decoding json: %v", err)
		return
	}

	loggedUser, err := cfg.db.GetUserByEmail(r.Context(), user.Email)
	if err != nil {
		log.Printf("Could not find user with that email: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	match, err := auth.CheckPasswordHash(user.Password, loggedUser.HashedPassword)
	if err != nil {
		log.Printf("matching password with hash: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	token, err := auth.MakeJWT(loggedUser.ID, cfg.jwt_secret, time.Hour*1)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create token", err)
		return
	}

	refresh_token := auth.MakeRefreshToken()

	now := time.Now().UTC()

	if !match {
		log.Print("login failed: incorrect password")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	r_token, err := cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token:     refresh_token,
		ExpiresAt: now.AddDate(0, 0, 60),
		RevokedAt: sql.NullTime{},
		UserID:    loggedUser.ID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create refresh token", err)
		return
	}

	type UserResp struct {
		ID            uuid.UUID `json:"id"`
		CreatedAT     string    `json:"created_at"`
		UpdatedAt     string    `json:"updated_at"`
		Email         string    `json:"email"`
		Token         string    `json:"token"`
		Refresh_token string    `json:"refresh_token"`
		IsChirpyRed   bool      `json:"is_chirpy_red"`
	}
	userResp := UserResp{
		ID:            uuid.UUID(loggedUser.ID),
		CreatedAT:     loggedUser.CreatedAt.Time.GoString(),
		UpdatedAt:     loggedUser.UpdatedAt.GoString(),
		Email:         loggedUser.Email,
		Token:         token,
		Refresh_token: r_token.Token,
		IsChirpyRed:   loggedUser.IsChirpyRed,
	}

	marshalledResp, err := json.Marshal(userResp)
	if err != nil {
		log.Printf("Failed to marshal userdata: %v", err)
	}
	w.WriteHeader(http.StatusOK)
	w.Write(marshalledResp)
}
