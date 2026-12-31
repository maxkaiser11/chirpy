package main

import (
	"encoding/json"
	"log"
	"net/http"
	"uuid"

	"github.com/maxkaiser11/chirpy/internal/auth"
	"github.com/maxkaiser11/chirpy/internal/database"
)

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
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

	passwordHash, err := auth.HashPassword(user.Password)
	if err != nil {
		log.Printf("hashing password: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	usr, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:          user.Email,
		HashedPassword: passwordHash,
	})
	if err != nil {
		log.Printf("Error creating user: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	type UserResp struct {
		ID          uuid.UUID `json:"id"`
		CreatedAT   string    `json:"created_at"`
		UpdatedAt   string    `json:"updated_at"`
		Email       string    `json:"email"`
		IsChirpyRed bool      `json:"is_chirpy_red"`
	}

	userResp := UserResp{
		ID:          uuid.UUID(usr.ID),
		CreatedAT:   usr.CreatedAt.Time.GoString(),
		UpdatedAt:   usr.UpdatedAt.GoString(),
		Email:       usr.Email,
		IsChirpyRed: usr.IsChirpyRed,
	}

	marshalledResp, err := json.Marshal(userResp)
	if err != nil {
		log.Printf("Failed to marshal userdata: %v", err)
	}
	w.WriteHeader(http.StatusCreated)
	w.Write(marshalledResp)
}
