package main

import (
	"encoding/json"
	//	"io"
	"log"
	"net/http"
	//	"fmt"
)

var data *URLShortener

type UrlOriginal struct {
	Url string `json:"url"`
}

type UrlShorten struct {
	Url      string `json:"original_url"`
	ShortUrl string `json:"“short_url”"`
}

func main() {

	data = NewURLShortener()

	// TODO: Настройка HTTP маршрутов
	// Используйте обработчики из handlers.go
	http.HandleFunc("/shorten", ShortenHandler)
	http.HandleFunc("/", OriginalHandler)

	// Запуск сервера
	port := "8080"
	log.Printf("🚀 Server starting on port %s", port)
	log.Printf("📝 Shorten: POST http://localhost:%s/shorten", port)
	log.Printf("❤️ Original: GET http://localhost:%s/", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func ShortenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Требуется Content-Type: application/json", http.StatusUnsupportedMediaType)
		return
	}

	var u UrlOriginal
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		http.Error(w, "Неверный формат данных: " + err.Error(), http.StatusBadRequest)
		return
	}

	var url_short string
	var err error
	if url_short, err = data.Shorten(u.Url); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusInternalServerError)
		return
	}

	res := UrlShorten{
		Url:      u.Url,
		ShortUrl: url_short,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(res)
}

func OriginalHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	short_link := r.URL.Path[1:]
	if len(short_link) != 6 {
		http.Error(w, "Некорректный путь", http.StatusBadRequest)
		return
	}

	var url_original string
	var err error
	if url_original, err = data.GetOriginal(short_link); err != nil {
		http.Error(w, "Элемент не найден", http.StatusNotFound)
		return
	}

	w.Header().Set("Location", url_original)
	w.WriteHeader(http.StatusFound)
}
