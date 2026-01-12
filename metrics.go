package main

import (
	"fmt"
	"net/http"
	"sync/atomic"
	"log"

	"github.com/akt777/chirpy/internal/database"
)

// a struct to create stateful handlers
// constains a var to count the number of site visits
type apiConfig struct {
	fileServerHits 		atomic.Int32
	dbQueries 			*database.Queries
	platform 			string
	secret 				string
	polkaKey			string
}

func (a *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.fileServerHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (a *apiConfig) handleMetrics(res http.ResponseWriter, req *http.Request) {
	res.Header().Add("Content-Type", "text/html")
	res.WriteHeader(http.StatusOK)
	content := fmt.Sprintf(`<html>
		<body>
			<h1>Welcome, Chirpy Admin</h1>
			<p>Chirpy has been visited %d times!</p>
		</body>
		</html>`, a.fileServerHits.Load())
	res.Write([]byte(content))
}

func (a *apiConfig) handleReset(res http.ResponseWriter, req *http.Request) {
	if a.platform != "dev" {
		res.WriteHeader(http.StatusForbidden)
		return
	}
	
	a.fileServerHits.Store(0)
	
	if err := a.dbQueries.ResetUserTable(req.Context()); err != nil {
		log.Printf("failed to reset user table: %v", err)
		res.WriteHeader(http.StatusInternalServerError)
		return
	}
	res.WriteHeader(http.StatusOK)
}