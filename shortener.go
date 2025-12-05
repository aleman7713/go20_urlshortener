// Бизнес-логика сокращения URL
package main

import (
	"crypto/rand"
	"fmt"
	"net/url"
	"sync"
	//    "encoding/base64"
)

// Структура
type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

// Конструктор
func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten создает короткий идентификатор для URL
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	// валидация URL
	if !isValidURL(originalURL) {
		return "", fmt.Errorf("Некорректный URL")
	}

	us.mu.Lock()
	defer us.mu.Unlock()

	// Проверяем: существует ли запись для данного URL
	new_ref := ""
	for key, value := range us.urls {
		if (value == originalURL) {
			new_ref = key
			break
		}
	}

	// генерация короткого ID
	if new_ref == "" {
		new_ref = generateShortID()
		for _, ok := us.urls[new_ref]; ok; {
			new_ref = generateShortID()
		}

		// сохранение в map
		us.urls[new_ref] = originalURL
	}

	return new_ref, nil
}

// GetOriginal возвращает оригинальный URL по короткому ID
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	// поиск в map
	value, ok := us.urls[shortID]
	// обработка отсутствующих ключей
	if ok {
		return value, nil
	} else {
		return "", fmt.Errorf("Элемент не найден")
	}
}

// generateShortID генерирует случайный короткий идентификатор
func generateShortID() string {
	// генерация случайной строки 6-8 символов
	s1 := rand.Text()
	s2 := s1[0:6]

	return s2
}

// isValidURL проверяет корректность URL
func isValidURL(str string) bool {
	// TODO: валидация URL
	_, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	} else {
		return true
	}
}
