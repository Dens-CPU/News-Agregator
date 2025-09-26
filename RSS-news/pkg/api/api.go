package api

import (
	"RSS-news/pkg/mongodb"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// Структура API
type API struct {
	Db *mongodb.MongoDB //База данных
	r  *mux.Router      //Маршрутизатор
}

// Конструктор для API
func New(db *mongodb.MongoDB) *API {
	api := API{}
	api.Db = db
	api.r = mux.NewRouter()
	api.endpoints()
	return &api
}

func (api *API) Router() *mux.Router {
	return api.r
}

// Обертка над ResponseWriter для логирования
type logsResponseWriter struct {
	http.ResponseWriter
	code int
}

func (api *API) endpoints() {
	api.r.Use(api.Logs)                                                                              //Логирование
	api.r.HandleFunc("/news", api.posts).Methods(http.MethodGet, http.MethodOptions)                 //Получение последних новостей
	api.r.HandleFunc("/news/{id}", api.fullDetailedNews).Methods(http.MethodGet, http.MethodOptions) //Получение детальной новости по ID
}

// Метод добавления HTTP-кода ответа
func (lrw *logsResponseWriter) WriteHeader(code int) {
	lrw.code = code
	lrw.ResponseWriter.WriteHeader(code)
}

// Логирование
func (api *API) Logs(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//Инициализация обертки
		lrw := &logsResponseWriter{w, 200}

		//Запуск следующего обработчика
		next.ServeHTTP(lrw, r)

		//Логирование
		reqID := r.Header.Get("X-Request-ID")
		log.Printf("\nIP: %s,\nResponse HTTP-code: %d,\nID: %s\n", r.RemoteAddr, lrw.code, reqID)
		fmt.Println()
	})
}

// Получение нвостей
func (api *API) posts(w http.ResponseWriter, r *http.Request) {
	//Извлечение Query-параметров из запроса
	titleParam := r.URL.Query().Get("title")
	pageParam := r.URL.Query().Get("page")
	// log.Println(titleParam, pageParam)

	News, err := api.Db.GetPosts(titleParam, pageParam)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(News)

}

// Получение детальной новости по ID
func (api *API) fullDetailedNews(w http.ResponseWriter, r *http.Request) {
	// Извлечения парметра запроса
	s := mux.Vars(r)["id"]
	id, err := strconv.Atoi(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	var news mongodb.Post
	news, err = api.Db.FullDetailedNews(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
	json.NewEncoder(w).Encode(&news)
}
