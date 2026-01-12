package main

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/akt777/chirpy/internal/auth"
	"github.com/akt777/chirpy/internal/database"
)

type responseToken struct {
	Token 	string		`json:"token"`
}

func (a *apiConfig) handleRefreshTokens(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := getRefreshToken(r, a)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusUnauthorized, "user unauthorized")
			return
		}
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	currentTime := time.Now()
	if currentTime.After(refreshToken.ExpiresAt) {
		respondWithError(w, http.StatusUnauthorized, "refresh token expired")
		return
	}
	if refreshToken.RevokedAt.Valid {
		respondWithError(w, http.StatusUnauthorized, "refresh token revoked")
		return
	}
	accessToken, err := auth.MakeJWT(refreshToken.UserID, a.secret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to create new access token")
		return
	}
	resToken := responseToken{
		Token: accessToken,
	}

	w.Header().Set("Content-Type","application/json")
	w.WriteHeader(http.StatusOK)
	write(&resToken, w)
}

func (a *apiConfig) handleRevokeRefreshToken(w http.ResponseWriter, r *http.Request) {
	refreshToken, err := getRefreshToken(r, a)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusUnauthorized, "user unauthorized")
			return
		}
		respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.dbQueries.RevokeRefreshToken(r.Context(), refreshToken.Token); err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to revoke refresh token")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func getRefreshToken(r *http.Request, a *apiConfig) (*database.RefreshToken, error) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		return &database.RefreshToken{}, err
	}
	refreshToken, err := a.dbQueries.FetchRefreshToken(r.Context(), token)
	if err != nil {
		return &database.RefreshToken{}, err
	}
	return &refreshToken, nil
}