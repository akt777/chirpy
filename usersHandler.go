package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	//"github.com/akt777/chirpy/internal/database"
	"github.com/akt777/chirpy/internal/auth"
	"github.com/akt777/chirpy/internal/database"
	"github.com/google/uuid"
)

type userParams struct {
	Email     			string		`json:"email"`
	Password  			string		`json:"password"`
}

type User struct {
	ID        			uuid.UUID		`json:"id"`
	CreatedAt 			time.Time		`json:"created_at"`
	UpdatedAt 			time.Time		`json:"updated_at"`
	Email    			string			`json:"email"`
	Token 	  			string			`json:"token"`
	RefreshToken  		string			`json:"refresh_token"`
	IsChirpyRed			bool			`json:"is_chirpy_red"`
}

func (apicfg *apiConfig)handleUser(w http.ResponseWriter, r *http.Request) {
	params, err := decodeAndHashPassword(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode or hash user")
		return
	}
	usr, err := apicfg.dbQueries.CreateUser(r.Context(), database.CreateUserParams{
		Email: params.Email,
		HashedPassword: params.Password,
	})
	if err != nil {
		log.Printf("failed to create user: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to create user")
		return
	}
	user := createResponseBody(usr)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	write(&user, w)
}	

func (a *apiConfig) handleUserUpdate(w http.ResponseWriter, r *http.Request) {
	usrID, err := validateUserToken(r.Header, a)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}
	params, err := decodeAndHashPassword(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Couldn't decode or hash update payload")
		return
	}
	usr, err := a.dbQueries.UpdateUserByID(r.Context(), database.UpdateUserByIDParams{
		ID: usrID,
		Email: params.Email,
		HashedPassword: params.Password,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't update email/password")
		return
	}
	user := createResponseBody(usr)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	write(&user, w)
}

func decodeAndHashPassword(r *http.Request) (*userParams, error) {
	var params userParams
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&params); err != nil {
		log.Printf("failed to decode json: %v", err)
		return &userParams{}, err
	}
	psw, err := auth.HashPassword(params.Password)
	if err != nil {
		log.Printf("hash password failed: %v", err)
		return &userParams{}, err
	}
	params.Password = psw
	return &params, nil
}

func createResponseBody (usr database.User) User {
	return User{
		ID:        usr.ID,
		CreatedAt: usr.CreatedAt,
		UpdatedAt: usr.UpdatedAt,
		Email:     usr.Email,
		IsChirpyRed: usr.IsChirpyRed,
	}
}