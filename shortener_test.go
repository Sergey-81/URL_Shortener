package main

import (
	"testing"
)

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{
			name:    "валидный HTTP URL",
			url:     "http://example.com",
			wantErr: false,
		},
		{
			name:    "валидный HTTPS URL с параметрами",
			url:     "https://google.com/search?q=golang&page=1",
			wantErr: false,
		},
		{
			name:    "валидный URL с поддоменом",
			url:     "https://api.example.com/v1/users",
			wantErr: false,
		},
		{
			name:    "невалидный URL - нет схемы",
			url:     "example.com",
			wantErr: true,
		},
		{
			name:    "невалидный URL - неправильная схема",
			url:     "ftp://example.com",
			wantErr: true,
		},
		{
			name:    "пустая строка",
			url:     "",
			wantErr: true,
		},
		{
			name:    "невалидный URL - только протокол",
			url:     "http://",
			wantErr: true,
		},
		{
			name:    "невалидный URL - пробелы",
			url:     "http://exam ple.com",
			wantErr: true,
		},
	}

	shortener := NewURLShortener()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)

			if (err != nil) != tt.wantErr {
				t.Errorf("Shorten() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if shortID == "" {
					t.Error("Shorten() вернул пустой shortID")
				}
				if len(shortID) < 6 || len(shortID) > 8 {
					t.Errorf("Shorten() вернул ID некорректной длины: %s (длина %d)", shortID, len(shortID))
				}

				original, err := shortener.GetOriginal(shortID)
				if err != nil {
					t.Errorf("GetOriginal() для %s вернул ошибку: %v", shortID, err)
				}
				if original != tt.url {
					t.Errorf("GetOriginal() = %s, ожидалось %s", original, tt.url)
				}
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()

	testURLs := []string{
		"https://golang.org",
		"https://github.com",
		"http://example.com",
	}

	ids := make([]string, len(testURLs))
	for i, url := range testURLs {
		id, err := shortener.Shorten(url)
		if err != nil {
			t.Fatalf("Не удалось добавить тестовый URL %s: %v", url, err)
		}
		ids[i] = id
	}

	tests := []struct {
		name    string
		shortID string
		want    string
		wantErr bool
	}{
		{
			name:    "существующий ID 1",
			shortID: ids[0],
			want:    testURLs[0],
			wantErr: false,
		},
		{
			name:    "существующий ID 2",
			shortID: ids[1],
			want:    testURLs[1],
			wantErr: false,
		},
		{
			name:    "существующий ID 3",
			shortID: ids[2],
			want:    testURLs[2],
			wantErr: false,
		},
		{
			name:    "несуществующий ID",
			shortID: "nonexist",
			want:    "",
			wantErr: true,
		},
		{
			name:    "пустой ID",
			shortID: "",
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := shortener.GetOriginal(tt.shortID)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetOriginal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && got != tt.want {
				t.Errorf("GetOriginal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestURLShortener_ShortenDuplicate(t *testing.T) {
	shortener := NewURLShortener()
	testURL := "https://example.com"

	id1, err := shortener.Shorten(testURL)
	if err != nil {
		t.Fatalf("Первый Shorten() вернул ошибку: %v", err)
	}

	id2, err := shortener.Shorten(testURL)
	if err != nil {
		t.Fatalf("Второй Shorten() вернул ошибку: %v", err)
	}

	url1, _ := shortener.GetOriginal(id1)
	url2, _ := shortener.GetOriginal(id2)

	if url1 != testURL || url2 != testURL {
		t.Errorf("Получены неверные оригинальные URL: %s, %s", url1, url2)
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"валидный HTTP", "http://example.com", true},
		{"валидный HTTPS", "https://example.com", true},
		{"с поддоменом", "https://api.example.com", true},
		{"с портом", "http://localhost:8080", true},
		{"с параметрами", "https://example.com?q=test", true},
		{"с путём", "https://example.com/users/123", true},
		{"без схемы", "example.com", false},
		{"только схема", "http://", false},
		{"пустая строка", "", false},
		{"неправильная схема", "ftp://example.com", false},
		{"пробелы", "http://exa mple.com", false},
		{"кириллица", "http://пример.рф", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidURL(tt.url); got != tt.want {
				t.Errorf("isValidURL(%q) = %v, want %v", tt.url, got, tt.want)
			}
		})
	}
}

func TestGenerateShortID(t *testing.T) {
	ids := make(map[string]bool)
	for i := 0; i < 100; i++ {
		id := generateShortID()
		if len(id) < 6 || len(id) > 8 {
			t.Errorf("Сгенерированный ID имеет некорректную длину: %s (длина %d)", id, len(id))
		}
		if ids[id] {
			t.Logf("Замечен дубликат ID: %s (это нормально для 100 попыток)", id)
		}
		ids[id] = true
	}
}

func TestRandomString(t *testing.T) {
	tests := []struct {
		name   string
		length int
	}{
		{"длина 6", 6},
		{"длина 7", 7},
		{"длина 8", 8},
		{"длина 10", 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := randomString(tt.length)
			if len(result) != tt.length {
				t.Errorf("randomString(%d) вернула строку длины %d, ожидалось %d",
					tt.length, len(result), tt.length)
			}
		})
	}
}