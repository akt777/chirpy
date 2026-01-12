package main

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/google/uuid"
)

func (a *apiConfig) handleDeleteChirpByID(w http.ResponseWriter, r *http.Request) {
	usrID, err := validateUserToken(r.Header, a)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}
	s := r.PathValue("chirpID")
	if s == "" {
		respondWithError(w, http.StatusBadRequest, "invalid chirp ID")
		return
	}
	id, err := uuid.Parse(s)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid uuid")
		return
	}
	c, err := a.dbQueries.GetChirpByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusNotFound, "chirp not found")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "could not fetch chirp")
		return
	}
	if c.UserID != usrID {
		respondWithError(w, http.StatusForbidden, "not authorized")
		return
	}
	if err := a.dbQueries.DeleteChirpByID(r.Context(), id); err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to delete chirp")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}