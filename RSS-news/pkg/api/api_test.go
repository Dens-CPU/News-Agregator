package api

import (
	"RSS-news/pkg/mongodb"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAPI_posts(t *testing.T) {
	db, err := mongodb.New("mongodb://127.0.0.1:27017/")
	if err != nil {
		t.Errorf("Ошибка подключения к БД")
	}
	api := New(db)

	//HTTP-запрос
	req := httptest.NewRequest(http.MethodGet, "/news", nil)

	//Обработчик для записи
	rr := httptest.NewRecorder()

	//Вызов обработчика
	api.r.ServeHTTP(rr, req)

	//Проверка кода ответа
	if rr.Code != http.StatusOK {
		t.Errorf("Код неверен:ожидали %d, получинли %d", http.StatusOK, rr.Code)
	}

	//Прочтение тела ответа
	b, err := io.ReadAll(rr.Body)
	if err != nil {
		t.Errorf("Не удалось раскодировать ответ: %v", err)
	}

	//Парсинг в формат JSON
	var dates mongodb.PaginatedPosts
	err = json.Unmarshal(b, &dates)
	if err != nil {
		t.Errorf("Ошибка парсинга:%v", err)
	}

	// Проверка кол-ва элементов

	if len(dates.Posts) == 0 {
		t.Errorf("Ошибка: ожидалось %d, получили %d", 0, len(dates.Posts))
	}
}
