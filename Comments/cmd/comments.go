package main

import (
	"Comments/pkg/api"
	"Comments/pkg/postges"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	//Подгрузка переменной окружения из .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Файл .env не обнаружен")
	}
	//Подключение к БД
	dsn := os.Getenv("DB_DSN")
	db, err := postges.New(dsn)
	if err != nil {
		log.Fatal("Не удалось подключиться к БД:", err)
	}
	log.Println("Подключение к БД успешно")

	//Инициализация API
	api := api.New(&db)

	//Запуск сервера http
	//Конфигурация сервера
	srv := &http.Server{
		Addr:    ":87",
		Handler: api.Router(),
	}

	//Канал для завершения работы
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	//Запуск сервера
	go func() {
		fmt.Println("HTTP server is started on localhost:87")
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
	fmt.Println("HTTP server stop on localhost:87")

}
