package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/akt777/chirpy/internal/auth"
	"github.com/akt777/chirpy/internal/database"
	"github.com/google/uuid"
)

func (a *apiConfig) handleUserLogin(w http.ResponseWriter, r *http.Request) {
	var usr userParams
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&usr); err != nil {
		log.Printf("failed to decode json: %v", err)
		respondWithError(w, http.StatusBadRequest, "Couldn't decode parameters")
		return
	}
	u, err := a.dbQueries.GetUserByEmail(r.Context(), usr.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
			return
		}
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	match, err := auth.CheckPasswordHash(usr.Password, u.HashedPassword)
	if err != nil || !match{
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}
	expiresIn := time.Hour
	token, err := auth.MakeJWT(u.ID, a.secret, expiresIn)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to generate access token")
		return
	}
	refreshToken, err := createRefreshToken(a, r, u.ID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to generate refresh access token")
		return
	}
	loggedUser := User{
		ID: u.ID,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		Email: u.Email,
		Token: token,
		RefreshToken: refreshToken,
		IsChirpyRed: u.IsChirpyRed,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	write(&loggedUser, w)
}

func createRefreshToken(a *apiConfig, r *http.Request, id uuid.UUID) (string, error) {
	token, err := auth.MakeRefreshToken()
	if err != nil {
		return "", err
	}
	expiry := time.Now().Add(60 * 24 * time.Hour)
	refreshToken, err := a.dbQueries.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		Token: token,
		UserID: id,
		ExpiresAt: expiry,
	})
	if err != nil {
		return "", err
	}
	return refreshToken.Token, nil
}
