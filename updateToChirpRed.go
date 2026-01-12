package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/akt777/chirpy/internal/auth"
	"github.com/akt777/chirpy/internal/database"
	"github.com/google/uuid"
)

type polka struct {
	Event string `json:"event"`
	Data struct {
		UserID	string  `json:"user_id"`
	} `json:"data"`
}

func (a *apiConfig) handleUpdateToChirpRed(w http.ResponseWriter, r *http.Request) {
	key, err := auth.GetPolkaKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "invalid header, provide Authorization")
		return
	}
	if key != a.polkaKey {
		respondWithError(w, http.StatusUnauthorized, "invalid api key")
		return
	}
	var webhookRequest polka
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&webhookRequest); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request format")
		return
	}
	if strings.ToLower(webhookRequest.Event) != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	id, err := uuid.Parse(webhookRequest.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid userID")
		return
	}
	_, err = a.dbQueries.UpdateToChirpRed(r.Context(), database.UpdateToChirpRedParams{
		ID: id,
		IsChirpyRed: true,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "no users for the given user id")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "failed to update to Chirp Red")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}