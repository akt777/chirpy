package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/akt777/chirpy/internal/auth"
	"github.com/akt777/chirpy/internal/database"
	"github.com/google/uuid"
)


type body struct {
	Body string `json:"body"`
	UserID uuid.UUID `json:"user_id"`
}

type errorBody struct {
	Error string `json:"error"`
}

type chirp struct {
	ID uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body string `json:"body"`
	UserID uuid.UUID `json:"user_id"`
}

var badWords = []string{"kerfuffle", "sharbert", "fornax"}

func (a *apiConfig) handleChirps(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondWithError(w, http.StatusMethodNotAllowed, "Invalid request")
		return
	}
	usrID, err := validateUserToken(r.Header, a)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, err.Error())
		return
	}
	b, err := read(r)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong.")
		return
	}

	if validateLength(b) == false {
		respondWithError(w, http.StatusBadRequest, "Chirp is too long.")
		return
	}

	removeProfanity(b)

	c, err := a.dbQueries.CreateChirp(r.Context(), database.CreateChirpParams{
		Body: b.Body,
		UserID: usrID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create Chirp!")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	post := chirp{
		ID: c.ID,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		Body: c.Body,
		UserID: c.UserID,
	}
	write(&post, w)
}

func validateUserToken(header http.Header, a *apiConfig) (uuid.UUID, error){
	tokenStr, err := auth.GetBearerToken(header)
	if err != nil {
		return uuid.Nil, err
	}
	id, err := auth.ValidateJWT(tokenStr, a.secret)
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

func validateLength(b *body) bool {
	if utf8.RuneCountInString(b.Body) > 140 {
		return false
	}
	return true
}

func removeProfanity(b *body){
	words := strings.Fields(b.Body)
	for i := range words {
		if slices.Contains(badWords, strings.ToLower(words[i])) {
			words[i] = "****"
		}
	}
	b.Body = strings.Join(words, " ")
}

func read(r *http.Request) (*body, error){
	b := body{}
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&b); err != nil {
		log.Printf("failed to parse request json: %s", err)
		return nil, err
	}
	return &b, nil
}

func write(b any, w http.ResponseWriter){
	data, err := json.Marshal(b)
	if err != nil {
		log.Printf("json marshaling failed %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Write(data)
}

func respondWithError(res http.ResponseWriter, code int, msg string) {
	e := errorBody{
		Error: msg,
	}
	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(code)
	write(&e, res)
}