package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/maxkaiser11/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type User struct {
		Email            string        `json:"email"`
		Password         string        `json:"password"`
		ExpiresInSeconds time.Duration `json:"expires_in_seconds,omitempty"`
	}

	user := User{}

	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&user)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("Error decoding json: %v", err)
		return
	}

	var expiresIn time.Duration
	if user.ExpiresInSeconds != 0 {
		expiresIn = user.ExpiresInSeconds
	} else {
		expiresIn = time.Hour * 1 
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

	token, err := auth.MakeJWT(loggedUser.ID, cfg.jwt_secret, expiresIn)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create token", err)
		return
	}

	if !match {
		log.Print("login failed: incorrect password")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	type UserResp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAT string    `json:"created_at"`
		UpdatedAt string    `json:"updated_at"`
		Email     string    `json:"email"`
		Token     string    `json:"token"`
	}
	userResp := UserResp{
		ID:        uuid.UUID(loggedUser.ID),
		CreatedAT: loggedUser.CreatedAt.Time.GoString(),
		UpdatedAt: loggedUser.UpdatedAt.GoString(),
		Email:     loggedUser.Email,
		Token:     token,
	}

	marshalledResp, err := json.Marshal(userResp)
	if err != nil {
		log.Printf("Failed to marshal userdata: %v", err)
	}
	w.WriteHeader(http.StatusOK)
	w.Write(marshalledResp)
}
