package main

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/maxkaiser11/chirpy/internal/auth"
)

func (cfg *apiConfig) handlerChirpyRedWebook(w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetApiKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "No apiKey", err)
		return
	}

	if apiKey != cfg.polkaKey {
		respondWithError(w, http.StatusUnauthorized, "Wrong apikey given", err)
		return
	}

	type Data struct {
		UserID uuid.UUID `json:"user_id"`
	}
	type UserReq struct {
		Event string `json:"event"`
		Data  Data   `json:"data"`
	}

	var userReq UserReq
	if err := json.NewDecoder(r.Body).Decode(&userReq); err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldnt decode request", err)
		return
	}

	if userReq.Event != "user.upgraded" {
		respondWithError(w, http.StatusNoContent, "Not upgraded", nil)
		return
	}

	_, err = cfg.db.UpdateChirpyRedStatus(r.Context(), userReq.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "failed to find user", err)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}
