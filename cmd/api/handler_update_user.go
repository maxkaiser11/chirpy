package main

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/maxkaiser11/chirpy/internal/auth"
	"github.com/maxkaiser11/chirpy/internal/database"
)

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "StatusUnauthorized", err)
		return
	}
	userID, err := auth.ValidateJWT(token, cfg.jwt_secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "failed to authenticate user", err)
		return
	}

	type UserReq struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var user UserReq

	err = json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "failed to decode body", err)
		return
	}

	if user.Email == "" || user.Password == "" {
		respondWithError(w, http.StatusBadRequest, "email and password are required", nil)
		return
	}

	hashed_password, err := auth.HashPassword(user.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to hash password", err)
		return
	}

	updatedUser, err := cfg.db.UpdateUser(r.Context(), database.UpdateUserParams{
		Email:          user.Email,
		HashedPassword: hashed_password,
		ID:             userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to update user", err)
		return
	}

	type UserResp struct {
		ID          uuid.UUID `json:"id"`
		Email       string    `json:"email"`
		IsChirpyRed bool      `json:"is_chirpy_red"`
	}

	respondWithJSON(w, http.StatusOK, UserResp{
		ID:          updatedUser.ID,
		Email:       updatedUser.Email,
		IsChirpyRed: updatedUser.IsChirpyRed,
	})
}
