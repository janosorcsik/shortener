package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

var database = NewDatabase()

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /shorten", shortenHandler)
	mux.HandleFunc("GET /shorten/{code}", redirectHandler)

	port := ":3030"
	fmt.Println("Server running on " + port)
	if err := http.ListenAndServe(port, logger(timer(mux))); err != nil {
		fmt.Printf("Error starting server: %v\n", err)
	}
}

func logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("Method: %s URL: %s\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func timer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		fmt.Printf("Duration: %v\n", time.Since(start))
	})
}

type URLRequest struct {
	URL string `json:"url"`
}

func shortenHandler(w http.ResponseWriter, r *http.Request) {
	var url URLRequest
	err := json.NewDecoder(r.Body).Decode(&url)
	defer r.Body.Close()

	if err != nil {
		http.Error(w, "Failed to parse request body", http.StatusBadRequest)
		return
	}

	if url.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	code, exists := database.GetByURL(url.URL)
	if !exists {
		code = GenerateShortCode(6)
		database.Set(code, url.URL)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"code": code})
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	url, exists := database.GetByCode(code)
	if !exists {
		http.Error(w, "Short code not found", http.StatusNotFound)
		return
	}

	fmt.Fprint(w, url)
}
