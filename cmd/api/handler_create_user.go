package main

import (
	"encoding/json"
	"fmt"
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
		fmt.Printf("Error decoding json %w", err)
		return
	}

	passwordHash, err := auth.HashPassword(user.Password)
	if err != nil {
		fmt.Printf("hashing passowrd: %w", err)
	}

	usr, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email: user.Email,
		HashedPassword: passwordHash,
	})
	if err != nil {
		fmt.Printf("Error creating user: %w", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	type UserResp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAT string    `json:"created_at"`
		UpdatedAt string    `json:"updated_at"`
		Email     string    `json:"email"`
	}

	userResp := UserResp{
		ID:        uuid.UUID(usr.ID),
		CreatedAT: usr.CreatedAt.Time.GoString(),
		UpdatedAt: usr.UpdatedAt.GoString(),
		Email:     usr.Email,
	}

	marshalledResp, err := json.Marshal(userResp)
	if err != nil {
		fmt.Errorf("Failed to marshal userdata: %w", err)
	}
	w.WriteHeader(http.StatusCreated)
	w.Write(marshalledResp)
}
