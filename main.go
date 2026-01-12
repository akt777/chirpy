package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/akt777/chirpy/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// load the dot env file to use 
	// it to access env variables
	if err := godotenv.Load(); err != nil {
		log.Printf("failed to load .env file: %v", err)
	}
	// get the db url from the env
	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	secret := os.Getenv("SECRET")
	polkaKey := os.Getenv("POLKA_KEY")
	// open a connection to the db
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("unable to open connection to the database")
	}
	// create a new dbQueries using sqlc generated databse
	dbQueries := database.New(db)

	const filepath = "."
	const port = "8080"

	a := apiConfig {
		fileServerHits: atomic.Int32{},
		dbQueries: dbQueries,
		platform: platform,
		secret: secret,
		polkaKey: polkaKey,
	}
	// creates a new ServeMux{} struct
	// a serveMux is a request router
	// it matches paths to a handler
	mux := http.NewServeMux()
	// create a handler for index.html
	fileserver := http.FileServer(http.Dir(filepath))
	mux.Handle("/app/", a.middlewareMetricsInc(http.StripPrefix("/app", fileserver)))
	mux.HandleFunc("GET /admin/metrics", a.handleMetrics)
	mux.HandleFunc("POST /admin/reset", a.handleReset)
	mux.HandleFunc("GET /api/healthz", healthHandler)
	mux.HandleFunc("POST /api/users", a.handleUser)
	mux.HandleFunc("POST /api/chirps", a.handleChirps)
	mux.HandleFunc("GET /api/chirps", a.handleFetchChirps)
	mux.HandleFunc("GET /api/chirps/{chirpID}", a.handleFetchChirpByID)
	mux.HandleFunc("POST /api/login", a.handleUserLogin)
	mux.HandleFunc("POST /api/refresh", a.handleRefreshTokens)
	mux.HandleFunc("POST /api/revoke", a.handleRevokeRefreshToken)
	mux.HandleFunc("PUT /api/users", a.handleUserUpdate)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", a.handleDeleteChirpByID)
	mux.HandleFunc("POST /api/polka/webhooks", a.handleUpdateToChirpRed)
	// creates a new server
	// it will use mux to handle the requests
	// it will listen on TCP port :8080
	srv := http.Server{
		Handler: mux,
		Addr: ":" + port,
	}
	
	log.Printf("Serving on port: %s", srv.Addr)

	// begin accepting http connections
	// binds to port :8080
	// uses handler mux to serve each request
	// it blocks until a server stops or an error occurs
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}