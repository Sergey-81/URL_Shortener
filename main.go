package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func main() {
	shortener := NewURLShortener()

	// Настройка маршрутов
	http.HandleFunc("/shorten", func(w http.ResponseWriter, r *http.Request) {
		ShortenHandler(w, r, shortener)
	})
	
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		RedirectHandler(w, r, shortener)
	})

	log.Println("🚀 Сервер запущен на :8080")
	log.Println("POST /shorten - сократить URL")
	log.Println("GET /{short_url} - редирект")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// ShortenHandler обрабатывает POST /shorten
func ShortenHandler(w http.ResponseWriter, r *http.Request, shortener *URLShortener) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	shortID, err := shortener.Shorten(req.URL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := map[string]string{
		"short_url":    shortID,
		"original_url": req.URL,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// RedirectHandler обрабатывает GET /{short_url}
func RedirectHandler(w http.ResponseWriter, r *http.Request, shortener *URLShortener) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Получаем короткий ID из пути
	shortID := strings.TrimPrefix(r.URL.Path, "/")
	if shortID == "" {
		http.Error(w, "Short URL is required", http.StatusNotFound)
		return
	}

	originalURL, err := shortener.GetOriginal(shortID)
	if err != nil {
		http.Error(w, "URL not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}