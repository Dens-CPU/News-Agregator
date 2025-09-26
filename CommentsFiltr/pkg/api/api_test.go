package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPI_censorOfComments(t *testing.T) {
	api := New()

	jsonBody := `{"content":"Это мой qwerty комментарий"}`

	//Создание нового запроса
	req := httptest.NewRequest(http.MethodPost, "/censor", bytes.NewReader([]byte(jsonBody)))
	req.Header.Set("Content-Type", "application/json")
	//Ответ
	rr := httptest.NewRecorder()

	//Тестовый сервер
	api.Router().ServeHTTP(rr, req)

	//Проверка кода ответа
	const want = 404
	if rr.Code != want {
		t.Errorf("Ошибка. Ожидали %d,получили %d", want, rr.Code)
	}

}
