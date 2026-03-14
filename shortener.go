package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/url"
	"sync"
)

// URLShortener хранит соответствия коротких и длинных URL
type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

// NewURLShortener создает новый экземпляр URLShortener
func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten создает короткий идентификатор для URL
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	// Валидация URL
	if !isValidURL(originalURL) {
		return "", fmt.Errorf("invalid URL: %s", originalURL)
	}

	// Генерация короткого ID
	shortID := generateShortID()

	// Сохранение в map (с блокировкой для потокобезопасности)
	us.mu.Lock()
	defer us.mu.Unlock()
	
	// Проверяем, не существует ли уже такой ID (на всякий случай)
	// В реальности вероятность коллизии мала, но добавим защиту
	if _, exists := us.urls[shortID]; exists {
		// Если коллизия, генерируем новый ID
		shortID = generateShortID()
	}
	
	us.urls[shortID] = originalURL
	return shortID, nil
}

// GetOriginal возвращает оригинальный URL по короткому ID
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	originalURL, exists := us.urls[shortID]
	if !exists {
		return "", fmt.Errorf("URL not found for short ID: %s", shortID)
	}
	return originalURL, nil
}

// generateShortID генерирует случайный короткий идентификатор (6-8 символов)
func generateShortID() string {
	// Генерируем 6 байт случайных данных (даст ~8 символов в base64)
	b := make([]byte, 6)
	_, err := rand.Read(b)
	if err != nil {
		// В случае ошибки используем менее безопасный, но работающий метод
		return randomString(6)
	}
	
	// Используем URL-safe base64 (без / и +)
	shortID := base64.URLEncoding.EncodeToString(b)
	// Обрезаем до 8 символов и убираем возможные =
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}
	return shortID
}

// randomString запасной метод генерации (если rand.Read не сработает)
func randomString(length int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		// Безопасно: используем i % len(letters)
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}

// isValidURL проверяет корректность URL
func isValidURL(str string) bool {
	if str == "" {
		return false
	}
	
	u, err := url.Parse(str)
	if err != nil {
		return false
	}
	
	// Проверяем, что схема HTTP или HTTPS
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	
	// Проверяем, что есть хост
	if u.Host == "" {
		return false
	}
	
	return true
}