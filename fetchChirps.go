package main

import (
	"database/sql"
	"errors"
	"net/http"
	"sort"

	"github.com/akt777/chirpy/internal/database"
	"github.com/google/uuid"
)


func (a *apiConfig) handleFetchChirps(w http.ResponseWriter, r *http.Request) {
	var posts []database.Chirp
	authorId := r.URL.Query().Get("author_id")
	sortBy := r.URL.Query().Get("sort")
	if authorId != "" {
		id, err := uuid.Parse(authorId)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "invalid uuid")
			return
		}
		p, err := a.dbQueries.GetAllChirpsByID(r.Context(), id)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "failed to fetch posts")
			return
		}
		posts = p
	} else {
		p, err := a.dbQueries.GetAllChirps(r.Context()); 
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "failed to fetch posts")
			return
		}
		posts = p
	}
	allChirps := make([]chirp, len(posts))
	for i := range posts {
		allChirps[i].ID = posts[i].ID
		allChirps[i].CreatedAt = posts[i].CreatedAt
		allChirps[i].UpdatedAt = posts[i].UpdatedAt
		allChirps[i].Body = posts[i].Body
		allChirps[i].UserID = posts[i].UserID
	}
	
	sort.Slice(allChirps, func(i, j int) bool {
		if sortBy == "desc" {
			return allChirps[i].CreatedAt.After(allChirps[j].CreatedAt)
		}
		return allChirps[i].CreatedAt.Before(allChirps[j].CreatedAt)
	})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	write(allChirps, w)
}

func (a *apiConfig) handleFetchChirpByID(w http.ResponseWriter, r *http.Request) {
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
	post := chirp{
		ID: c.ID,
		CreatedAt: c.CreatedAt,
		UpdatedAt: c.UpdatedAt,
		Body: c.Body,
		UserID: c.UserID,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	write(post, w)
}