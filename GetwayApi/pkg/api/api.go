package api

import (
	"GetwayAPI/pkg"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/mux"
)

// Структура коментария
// type Comment struct {
// 	commentID string // ID-коментария
// 	content   string //Содержание
// }

// Структура API
type API struct {
	r *mux.Router //маршрутизатор
}

// Конструктор для инициализации API
func New() *API {
	api := API{}
	api.r = mux.NewRouter()
	api.endpoints()
	return &api
}

func (api *API) Router() *mux.Router {
	return api.r
}

// Структура для обертки ResponseWriter
type logsResponeWriter struct {
	http.ResponseWriter
	code int
}

// Регистрация методов API
func (api *API) endpoints() {
	api.r.Use(api.Request_Id)                                                                       //Определение request_id для запроса
	api.r.Use(api.Logs)                                                                             //Логирование
	api.r.HandleFunc("/news", api.news).Methods(http.MethodGet, http.MethodOptions)                 //Получение списка новостей
	api.r.HandleFunc("/news/{id}", api.newsFullDetails).Methods(http.MethodGet, http.MethodOptions) //Получение детальной новости
	api.r.HandleFunc("/comments", api.postComments).Methods(http.MethodPost)                        //Добавление коментария

}

// Генератор случайных числе
func init() {
	rand.New(rand.NewSource(10))
}

// Определение request_id
func (api *API) Request_Id(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		reqId := q.Get("request_id")

		//Генерация request_id при его отсутсвии в запросе
		if reqId == "" {
			reqId = strconv.Itoa(rand.Intn(900000) + 100000)
		}
		ctx := context.WithValue(r.Context(), "X-Request-ID", reqId)

		//Удалние параметра из строки запроса
		q.Del("request_id")
		r.URL.RawQuery = q.Encode()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Запись кода ответа в оболочку logsResponseWriter
func (lrw *logsResponeWriter) WriteHeader(code int) {
	lrw.code = code
	lrw.ResponseWriter.WriteHeader(code)
}

// Логирование
func (api *API) Logs(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//Инициализация обертки ответчика
		lrw := &logsResponeWriter{w, 200}

		//Запуск следующего обработчика
		next.ServeHTTP(lrw, r)

		//Логирование
		reqID, _ := r.Context().Value("X-Request-ID").(string)
		log.Printf("\nIP: %s,\nResponse HTTP-code: %d,\nRequest ID: %s\n", r.RemoteAddr, lrw.code, reqID)
		fmt.Println()
	})
}

// Получение списка новостей
func (api *API) news(w http.ResponseWriter, r *http.Request) {

	//Извлечение Query-параметров из запроса. Извлекается вся строка с параметрами
	filtrParams := r.URL.RawQuery

	//Извлечение request_id из контекста запроса
	reqId := r.Context().Value("X-Request-ID").(string)

	//Формирование адреса запроса в службу news
	URL := "http://localhost:88/news" + "?" + filtrParams

	//Формирование запроса
	req, err := http.NewRequest("GET", URL, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	//Установка заголока запроса (request_id)
	req.Header.Set("X-Request-ID", reqId)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
	if resp == nil {
		http.Error(w, "empty response from upstream", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	//Установка конкретного типа передаваемых данных
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// Получение детальной новости
func (api *API) newsFullDetails(w http.ResponseWriter, r *http.Request) {
	// Извлечение параметра
	id := mux.Vars(r)["id"]

	var wg sync.WaitGroup
	resultChan := make(chan interface{}, 2)

	//Извлечение request_id из запроса
	reqID := r.Context().Value("X-Request-ID").(string)

	//Запрос в службу news по URL
	wg.Add(1)
	go func() {
		defer wg.Done()
		//Формирование нового запроса
		req, err := http.NewRequest("GET", "http://localhost:88/news/"+id, nil)
		if err != nil {
			resultChan <- err
			return
		}

		//Установка заголовка запроса(request_id)
		req.Header.Set("X-Request-ID", reqID)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		if resp == nil {
			http.Error(w, "empty response from upstream", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		//Парсинг полученных данных
		var news pkg.Post
		err = json.NewDecoder(resp.Body).Decode(&news)
		if err != nil {
			resultChan <- err
			return
		}

		//Отправка данных в канал
		resultChan <- news
	}()

	//Запрос в службу комментариев
	wg.Add(1)
	go func() {
		defer wg.Done()

		//Формирование нового запроса
		req, err := http.NewRequest("GET", "http://localhost:87/comments/"+id, nil)
		if err != nil {
			resultChan <- err
			return
		}

		//Установка заголовка запроса(request_id)
		req.Header.Set("X-Request-ID", reqID)

		client := &http.Client{}
		resp, err := client.Do(req)
		if err != nil {
			resultChan <- err
		}
		if resp == nil {
			http.Error(w, "empty response from upstream", http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		var comments []pkg.Comment
		err = json.NewDecoder(resp.Body).Decode(&comments)
		if err != nil {
			resultChan <- err
			return
		}
		resultChan <- comments
	}()
	wg.Wait()
	close(resultChan)
	var news pkg.NewsFullDetailed
	var (
		post     pkg.Post
		comments []pkg.Comment
	)

	for res := range resultChan {
		switch v := res.(type) {
		case error:
			http.Error(w, v.Error(), http.StatusBadGateway)
			return
		case []pkg.Comment:
			comments = v
		case pkg.Post:
			post = v
		}
	}
	news = pkg.NewsFullDetailed{
		Id:       post.Id,
		Title:    post.Title,
		Content:  post.Content,
		PubTime:  post.PubTime,
		Comments: comments,
	}

	//Ответ клиенту
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	err := json.NewEncoder(w).Encode(&news)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

}

// Добавление коментария
func (api *API) postComments(w http.ResponseWriter, r *http.Request) {
	//Извлечение request_id и запроса
	reqID := r.Context().Value("X-Request-ID").(string)
	//Формирование адреса запроса в службу comments
	URL := "http://localhost:87/comments"

	//Формирвование запроса пубдикации
	req, err := http.NewRequest("POST", URL, r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}

	//Установка заголовка запроса
	req.Header.Set("X-Request-ID", reqID)

	//Выполнение запроса
	client := &http.Client{}
	_, err = client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
	defer r.Body.Close()
}
