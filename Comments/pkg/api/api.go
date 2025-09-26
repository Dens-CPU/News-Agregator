package api

import (
	"Comments/pkg/postges"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// Структура API
type API struct {
	r  *mux.Router      //Маршрутизатор
	Db *postges.Storage //База данных
}

func New(db *postges.Storage) *API {
	api := API{}
	api.Db = db
	api.r = mux.NewRouter()
	api.endpoints()
	return &api
}

func (api *API) Router() *mux.Router {
	return api.r
}

// Структура LogsResponseWriter для логирования
type LogsResponseWriter struct {
	http.ResponseWriter
	code int
}

// Определение метода WriteHaeder
func (lrw *LogsResponseWriter) WriteHeader(code int) {
	lrw.code = code
	lrw.ResponseWriter.WriteHeader(code)
}

func (api *API) endpoints() {
	api.r.Use(api.Logs)
	api.r.HandleFunc("/comments/{id}", api.GetComments).Methods(http.MethodGet, http.MethodOptions) //Получние комментариев по ID новости
	api.r.HandleFunc("/comments", api.AddComment).Methods(http.MethodPost, http.MethodOptions)      //Добваление комментария к новости
}

// Обработчик запроса получения комментариев
func (api *API) GetComments(w http.ResponseWriter, r *http.Request) {

	//Извлечение парамера id из запроса
	s := mux.Vars(r)["id"]
	id, err := strconv.Atoi(s)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	var comments []*postges.PostComments
	comments, err = api.Db.GetComm(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
	json.NewEncoder(w).Encode(comments)
}

// Обработчик доваления комментариев к посту
func (api *API) AddComment(w http.ResponseWriter, r *http.Request) {
	var comment postges.Comment
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	err = json.Unmarshal(bodyBytes, &comment)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	//Ценурирование комментария

	URL := "http://localhost:86/censor" //Адрес сервиса цензуририрования

	//Создание запроса на для сервиса цензурирования
	req, err := http.NewRequest("POST", URL, bytes.NewReader([]byte(bodyBytes)))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	reqID := r.Header.Get("X-Request-ID")

	req.Header.Set("X-Request-ID", reqID) //Добавление в запрос ID запроса
	defer r.Body.Close()

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
	if resp == nil {
		http.Error(w, "empty response from upstream", http.StatusBadGateway)
		return
	}

	//Установка флага в зависимотси от кода ответа
	var flag string
	if resp.StatusCode != 200 {
		flag = "red"
	} else {
		flag = "green"
	}

	err = api.Db.AddComment(comment, flag)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
}

// Логирование
func (api *API) Logs(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lrw := &LogsResponseWriter{w, 200}
		next.ServeHTTP(lrw, r)
		reqID := r.Header.Get("X-Request-ID")
		log.Printf("\nIP:%s,\nResponse HTTP-code:%d,\nID:%s", r.RemoteAddr, lrw.code, reqID)
		fmt.Println()
	})
}
