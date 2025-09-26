package api_test

import (
	"Comments/pkg/api"
	"Comments/pkg/postges"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPI_GetComments(t *testing.T) {
	db, err := postges.New("postgres://postgres:12345@127.0.0.1:5432/Comments")
	if err != nil {
		t.Errorf("Ошибка подключения к БД:%v", err)
	}
	api := api.New(&db)

	//Формирование запроса
	req := httptest.NewRequest(http.MethodGet, "/comments/1", nil)

	rr := httptest.NewRecorder()
	api.Router().ServeHTTP(rr, req)

	//Проверка кода ответа
	if rr.Code != http.StatusOK {
		t.Errorf("Ошибка.Ожидалось %v, получили %v", http.StatusOK, rr.Code)
	}

	//Прочтение тела ответа
	b, err := io.ReadAll(rr.Body)
	if err != nil {
		t.Errorf("Ошибка прочтения тела ответа: %v", err)
	}
	var comments []*postges.PostComments
	//Декодирование Json в массив заказов
	err = json.Unmarshal(b, &comments)
	if err != nil {
		t.Errorf("Ошибка декодирвоания:%v", err)
	}

	if len(comments) == 0 {
		t.Errorf("Ошибка. Ожидался %d, получили %d", len(comments), 0)
	}
}

func TestAPI_AddComment(t *testing.T) {
	db, err := postges.New("postgres://postgres:12345@127.0.0.1:5432/Comments")
	if err != nil {
		t.Errorf("Ошибка подключения к БД:%v", err)
	}
	api := api.New(&db)
	jsonBody := `{
    "content": "Это мой qwerty комментарий",
    "author": "Denis",
    "idPost": 1,
    "idParentCom": null
}`
	req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewReader([]byte(jsonBody)))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	api.Router().ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("Ошибка. Ожидали %v, получили %v", http.StatusOK, rr.Code)
	}

}
