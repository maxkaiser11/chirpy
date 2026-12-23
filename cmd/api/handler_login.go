package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/maxkaiser11/chirpy/internal/auth"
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
		fmt.Printf("Error decoding json %w", err)
		return
	}

	loggedUser, err := cfg.db.GetUserByEmail(r.Context(), user.Email)
	if err != nil {
		fmt.Printf("Could not find user with that email: %w", err)
		return
	}

	match, err := auth.CheckPasswordHash(user.Password, loggedUser.HashedPassword)
	if err != nil {
		fmt.Printf("matching password with hash: %w", err)
		return
	}

	if !match {
		fmt.Printf("bad request: %w", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	type UserResp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAT string    `json:"created_at"`
		UpdatedAt string    `json:"updated_at"`
		Email     string    `json:"email"`
	}
	userResp := UserResp{
		ID:        uuid.UUID(loggedUser.ID),
		CreatedAT: loggedUser.CreatedAt.Time.GoString(),
		UpdatedAt: loggedUser.UpdatedAt.GoString(),
		Email:     loggedUser.Email,
	}

	marshalledResp, err := json.Marshal(userResp)
	if err != nil {
		fmt.Errorf("Failed to marshal userdata: %w", err)
	}
	w.WriteHeader(http.StatusOK)
	w.Write(marshalledResp)
}
