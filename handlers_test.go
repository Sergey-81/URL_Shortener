package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestShortenHandler(t *testing.T) {
	shortener := NewURLShortener()

	tests := []struct {
		name           string
		requestBody    map[string]string
		expectedStatus int
		expectShortID  bool
	}{
		{
			name: "валидный запрос",
			requestBody: map[string]string{
				"url": "https://example.com",
			},
			expectedStatus: http.StatusOK,
			expectShortID:  true,
		},
		{
			name: "валидный запрос с параметрами",
			requestBody: map[string]string{
				"url": "https://google.com/search?q=golang",
			},
			expectedStatus: http.StatusOK,
			expectShortID:  true,
		},
		{
			name: "невалидный URL",
			requestBody: map[string]string{
				"url": "not-a-url",
			},
			expectedStatus: http.StatusBadRequest,
			expectShortID:  false,
		},
		{
			name: "пустой URL",
			requestBody: map[string]string{
				"url": "",
			},
			expectedStatus: http.StatusBadRequest,
			expectShortID:  false,
		},
		{
			name: "отсутствует поле url",
			requestBody: map[string]string{
				"wrong": "value",
			},
			expectedStatus: http.StatusBadRequest,
			expectShortID:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Подготовка запроса
			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			// Запись ответа
			w := httptest.NewRecorder()
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ShortenHandler(w, r, shortener)
			})
			handler.ServeHTTP(w, req)

			// Проверка статуса
			if w.Code != tt.expectedStatus {
				t.Errorf("Ожидался статус %d, получен %d", tt.expectedStatus, w.Code)
			}

			// Проверка тела ответа для успешных запросов
			if tt.expectedStatus == http.StatusOK {
				var response map[string]string
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Fatalf("Не удалось распарсить ответ: %v", err)
				}

				if tt.expectShortID {
					shortURL, ok := response["short_url"]
					if !ok {
						t.Error("В ответе отсутствует поле short_url")
					}
					if len(shortURL) < 6 || len(shortURL) > 8 {
						t.Errorf("Некорректная длина short_url: %s", shortURL)
					}

					originalURL, ok := response["original_url"]
					if !ok {
						t.Error("В ответе отсутствует поле original_url")
					}
					if originalURL != tt.requestBody["url"] {
						t.Errorf("original_url = %s, ожидалось %s", originalURL, tt.requestBody["url"])
					}
				}
			}
		})
	}
}

func TestRedirectHandler(t *testing.T) {
	shortener := NewURLShortener()

	// Добавляем тестовый URL
	testURL := "https://example.com"
	shortID, err := shortener.Shorten(testURL)
	if err != nil {
		t.Fatalf("Не удалось добавить тестовый URL: %v", err)
	}

	tests := []struct {
		name           string
		shortID        string
		expectedStatus int
		expectedURL    string
	}{
		{
			name:           "существующий ID",
			shortID:        shortID,
			expectedStatus: http.StatusFound,
			expectedURL:    testURL,
		},
		{
			name:           "несуществующий ID",
			shortID:        "nonexist",
			expectedStatus: http.StatusNotFound,
			expectedURL:    "",
		},
		{
			name:           "пустой ID",
			shortID:        "",
			expectedStatus: http.StatusNotFound,
			expectedURL:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/"+tt.shortID, nil)
			w := httptest.NewRecorder()

			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				RedirectHandler(w, r, shortener)
			})
			handler.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Ожидался статус %d, получен %d", tt.expectedStatus, w.Code)
			}

			if tt.expectedStatus == http.StatusFound {
				location := w.Header().Get("Location")
				if location != tt.expectedURL {
					t.Errorf("Location = %s, ожидалось %s", location, tt.expectedURL)
				}
			}
		})
	}
}

func TestShortenHandler_InvalidJSON(t *testing.T) {
	shortener := NewURLShortener()
	
	// Некорректный JSON
	invalidJSON := []byte(`{"url": "https://example.com",}`)
	
	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewReader(invalidJSON))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ShortenHandler(w, r, shortener)
	})
	handler.ServeHTTP(w, req)
	
	if w.Code != http.StatusBadRequest {
		t.Errorf("Для некорректного JSON ожидался статус 400, получен %d", w.Code)
	}
}

func TestShortenHandler_WrongMethod(t *testing.T) {
	shortener := NewURLShortener()
	
	req := httptest.NewRequest(http.MethodGet, "/shorten", nil)
	w := httptest.NewRecorder()
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ShortenHandler(w, r, shortener)
	})
	handler.ServeHTTP(w, req)
	
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Для GET запроса ожидался статус 405, получен %d", w.Code)
	}
}

func TestRedirectHandler_WrongMethod(t *testing.T) {
	shortener := NewURLShortener()
	
	req := httptest.NewRequest(http.MethodPost, "/abc123", nil)
	w := httptest.NewRecorder()
	
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		RedirectHandler(w, r, shortener)
	})
	handler.ServeHTTP(w, req)
	
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Для POST запроса ожидался статус 405, получен %d", w.Code)
	}
}