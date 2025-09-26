package api

import (
	censorship "FirstMicroserviceApp/CommentsFiltr/pkg/censor"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// Структура API
type API struct {
	r *mux.Router //Маршрутизатор
}

func New() API {
	api := API{}
	api.r = mux.NewRouter()
	api.endpoints()
	return api
}

func (api *API) Router() *mux.Router {
	return api.r
}

// Структура LogsResponseWriter
type LogsResponseWriter struct {
	http.ResponseWriter
	code int
}

func (api *API) endpoints() {
	api.r.Use(api.Logs)
	api.r.HandleFunc("/censor", api.censorOfComments).Methods(http.MethodPost)
}

// Цензурирование
func (api *API) censorOfComments(w http.ResponseWriter, r *http.Request) {
	var comment censorship.Comment
	json.NewDecoder(r.Body).Decode(&comment)
	defer r.Body.Close()
	resp := censorship.Censor(comment.Content)
	if !resp {
		w.WriteHeader(404)
	} else {
		w.WriteHeader(200)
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

// Метод WriteHeader для LogsResponseWriter
func (lrw *LogsResponseWriter) WriteHeader(code int) {
	lrw.code = code
	lrw.ResponseWriter.WriteHeader(code)
}
