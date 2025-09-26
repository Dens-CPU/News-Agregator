package api

import (
	"GetwayAPI/pkg"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestAPI_news(t *testing.T) {
	api := New()

	//Создание нового запроса
	req := httptest.NewRequest(http.MethodGet, "/news", nil)

	rr := httptest.NewRecorder()

	api.r.ServeHTTP(rr, req)

	//Проверка кода ответа
	if rr.Code != http.StatusOK {
		t.Errorf("Ошибка. Ожидали %v, получили %v", http.StatusOK, rr.Code)
	}

	//Проверка наличия содержимого
	var news pkg.PaginatedPosts
	json.NewDecoder(rr.Body).Decode(&news)
	if len(news.Posts) == 0 {
		t.Errorf("Ошибка. Ожидался не 0")
	}
}

func TestAPI_newsFullDetails(t *testing.T) {
	api := New()

	//Создание нового запроса
	req := httptest.NewRequest(http.MethodGet, "/news/1", nil)
	rr := httptest.NewRecorder()
	api.r.ServeHTTP(rr, req)

	//Проверка кода ответа
	if rr.Code != http.StatusOK {
		t.Errorf("Ошибка. Ожидали %v, получили %v", http.StatusOK, rr.Code)
	}

	var detailNews pkg.NewsFullDetailed
	err := json.NewDecoder(rr.Body).Decode(&detailNews)
	if err != nil {
		t.Errorf("Ошибка декодирования: %v", err)
	}
	if reflect.DeepEqual(detailNews, pkg.NewsFullDetailed{}) {
		t.Errorf("Ошибка.Ожидалось, что структура не пуста")
	}

}

func TestAPI_postComments(t *testing.T) {
	api := New()

	//Тело запроса
	jsonBody := `{
  	"content": "Это мой qwerty комментарий",
    "author": "Denis",
    "idPost": 1,
    "idParentCom": null
}`
	//Создание запроа
	req := httptest.NewRequest(http.MethodPost, "/comments", bytes.NewReader([]byte(jsonBody)))
	rr := httptest.NewRecorder()
	api.r.ServeHTTP(rr, req)

	//Проверка кода ответа
	if rr.Code != http.StatusOK {
		t.Errorf("Ошибка. Ожидалось %v, получили %v", http.StatusOK, rr.Code)
	}
}
