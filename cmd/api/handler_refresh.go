package main

import (
	"net/http"
	"time"

	"github.com/maxkaiser11/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No Bearer token found", err)
		return
	}

	refreshToken, err := cfg.db.FindRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Token doesnt exist", err)
		return
	}

	jwt_string, err := auth.MakeJWT(refreshToken.UserID, cfg.jwt_secret, time.Hour*1)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create jwt_string", err)
		return
	}

	type Resp struct {
		Token string `json:"token"`
	}

	respondWithJSON(w, http.StatusOK, Resp{
		Token: jwt_string,
	})
}

func (cfg *apiConfig) handlerRevokeRefresh(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No Bearer token found", err)
		return
	}
	refreshToken, err := cfg.db.FindRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Token doesnt exist", err)
		return
	}

	_, err = cfg.db.UpdateRevokedAt(r.Context(), refreshToken.Token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Failed to revoke token", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
