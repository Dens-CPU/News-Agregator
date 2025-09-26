package main

import (
	"FirstMicroserviceApp/CommentsFiltr/pkg/api"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	//Инициализация API
	api := api.New()

	//Запуск сервера http
	//Конфигурация сервера
	srv := &http.Server{
		Addr:    ":86",
		Handler: api.Router(),
	}

	//Канал для завершения работы
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	//Запуск сервера
	go func() {
		fmt.Println("HTTP server is started on localhost:86")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Ошибка работы сервера:", err)
		}
	}()

	//Ожидание Ctrl+C
	<-stop

	//Создание контекста для корректного закрытия всех соединений
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Println("Ошибка завершения работы сервера:", err)
	}
	fmt.Println("HTTP server stop on localhost:86")
}
