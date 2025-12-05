package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOriginalHandler(t *testing.T) {

	tests := []struct {
		name			string
		is_post     	bool
		short_code      string
		status			int
	}{
		{ "корректный url", false, "", http.StatusFound },
		{ "некорректный POST", true, "", http.StatusMethodNotAllowed },
		{ "несуществующий короткий код", false, "$$$$$$", http.StatusNotFound },
		{ "некорректный короткий код (>6)", false, "1234567", http.StatusBadRequest },
		{ "некорректный короткий код (<6)", false, "12345", http.StatusBadRequest },
		{ "некорректный путь", false, "we/123456", http.StatusBadRequest },
	}

	// -----------------------------------
	// Загружаем одно значение
	// -----------------------------------
	original_link := "https://www.google.com/"

	body := strings.NewReader(`{"url": "https://www.google.com/"}`)
	req := httptest.NewRequest("POST", "/shorten", body)
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()

	data = NewURLShortener()
	ShortenHandler(w, req)

	res := w.Result() // объект типа *http.Response
	defer res.Body.Close()

	var short UrlShorten
	if err := json.NewDecoder(res.Body).Decode(&short); err != nil {
		t.Fatalf("ошибка при формировании короткой ссылки %s", err.Error())
	}

	// -----------------------------------
	// Тесты
	// -----------------------------------
	for _, tt := range tests {
		// Для параллельных тестов
		tt := tt // копия переменной (иначе все под-тесты будут ссылаться на одну и ту же структуру)
		
		t.Run(tt.name, func(t *testing.T){
			// Для параллельных тестов
			t.Parallel()

			// -----------------------------------
			// Проверяем загруженное значение
			// -----------------------------------
			var req2 *http.Request
			if !tt.is_post {
				if len(tt.short_code) == 0 {
					req2 = httptest.NewRequest("GET", fmt.Sprintf("/%s", short.ShortUrl), nil)
				} else {
					req2 = httptest.NewRequest("GET", fmt.Sprintf("/%s", tt.short_code), nil)
				}
			} else {
				req2 = httptest.NewRequest("POST", "/qweasd", nil)
			}
			w2 := httptest.NewRecorder()

			OriginalHandler(w2, req2)

			res2 := w2.Result() // объект типа *http.Response
			defer res2.Body.Close()

			// Проверка статуса ответа
			if res2.StatusCode != tt.status {
				t.Errorf("ожидали статус %d, получили %d", tt.status, res2.StatusCode)
			}

			if res2.StatusCode == http.StatusFound {
				// Проверка заголовка
				if res2.Header.Get("Location") != original_link {
					t.Errorf("Исходная ссылка не верна, ожидали '%s', получили '%s'",
						original_link, res2.Header.Get("Location"))
				}
			}
		})
	}
}

func TestShortenHandler(t *testing.T) {

	tests := []struct {
		name			string
		is_post     	bool
		is_content_json	bool
		body        	string
		status			int
	}{
		{ "корректный url http", true, true, `{"url": "https://www.google.com/"}`, http.StatusOK },
		{ "корректный url https", true, true, `{"url": "https://www.google.com/"}`, http.StatusOK },
		{ "некорректный content", true, false, `{"url": "https://www.google.com/"}`, http.StatusUnsupportedMediaType },
		{ "некорректный GET", false, true, "", http.StatusMethodNotAllowed },
		{ "некорректный body https", true, true, `"url: "https://www.google.com/"}`, http.StatusBadRequest },
		{ "некорректный url без домена", true, true, `{"url": "www.google./"}`, http.StatusInternalServerError },
	}

	for _, tt := range tests {
		// Для параллельных тестов
		tt := tt // копия переменной (иначе все под-тесты будут ссылаться на одну и ту же структуру)
		
		t.Run(tt.name, func(t *testing.T){
			// Для параллельных тестов
			t.Parallel()

			var req *http.Request
			if tt.is_post {
				body := strings.NewReader(tt.body)
				req = httptest.NewRequest("POST", "/shorten", body)
			} else {
				req = httptest.NewRequest("GET", "/shorten", nil)
			}

			if tt.is_content_json {
				req.Header.Set("Content-Type", "application/json")
			}

			w := httptest.NewRecorder()

			data = NewURLShortener()
			ShortenHandler(w, req)

			res := w.Result() // объект типа *http.Response
			defer res.Body.Close()

			// Проверка статуса ответа
			if res.StatusCode != tt.status {
				t.Errorf("ожидали статус %d, получили %d", tt.status, res.StatusCode)
			}

			// Проверка тела ответа
			if res.StatusCode == http.StatusOK {

				var sh UrlShorten
				if err := json.NewDecoder(res.Body).Decode(&sh); err != nil {
					t.Fatalf("ошибка при формировании короткой ссылки: %s", err.Error())
					return
				}

				if len(sh.ShortUrl) != 6 {
					t.Errorf("короткая ссылка не соответствует длине в 6 символов: '%s'", sh.ShortUrl)
				}

				// Проверка заголовка
				if res.Header.Get("Content-Type") != "application/json" {
					t.Errorf("ожидали Content-Type application/json, получили %s", res.Header.Get("Content-Type"))
				}
			}
		})
	}
}
