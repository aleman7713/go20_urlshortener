package main

import "testing"

func Test_Shorten (t *testing.T) {
	tests := []struct {
		name		string
		value       string
		expected	bool
	}{
		{ "корректный буквы http", "http://www.google.com/", true },
		{ "корректный буквы https", "https://www.google.com/", true },
		{ "корректный с ?", "https://www.google.com/search?q=go", true },
		{ "корректный буквы и цифры", "https://www.google123.com/", true },
		{ "некорректный без домена", "www.google.", false },
	}
	
	for _, tt := range tests {
		// Для параллельных тестов
		tt := tt // копия переменной (иначе все под-тесты будут ссылаться на одну и ту же структуру)
		
		t.Run(tt.name, func(t *testing.T){
			// Для параллельных тестов
			t.Parallel()

			v := NewURLShortener()
			
			_, err := v.Shorten(tt.value)
			if (err == nil) != tt.expected {
				t.Errorf ("проверка не пройдена для %s", tt.value)
			}
		})
	}
}


func Test_GetOriginal (t *testing.T) {
	tests := []struct {
		name		string
		value1      string
		value2      string
	}{
		{ "разные значения", "http://www.google.com/", "http://www.mail.ru/" },
		{ "одинаковые значения", "https://www.google.com/", "https://www.google.com/" },
	}
	
	for _, tt := range tests {
		// Для параллельных тестов
		tt := tt // копия переменной (иначе все под-тесты будут ссылаться на одну и ту же структуру)
		
		t.Run(tt.name, func(t *testing.T){
			// Для параллельных тестов
			t.Parallel()

			v := NewURLShortener()
			
			val1, err1 := v.Shorten(tt.value1)
			val2, err2 := v.Shorten(tt.value2)

			if (err1 != nil) || (err2 != nil) {
				t.Error ("возникла ошибка в Shorten")
			}

			if (tt.value1 == tt.value2) && (val1 != val2) {
				t.Error ("возникла ошибка при работе с одинаковыми значениями")
			}

			if (tt.value1 != tt.value2) && (val1 == val2) {
				t.Error ("возникла ошибка при работе с разными значениями")
			}
		})
	}
}
