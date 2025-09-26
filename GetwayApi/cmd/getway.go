package main

import (
	"GetwayAPI/pkg/api"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	//Регистрация API-обработчика
	apiServer := api.New()

	//Создание конфигурации серврера
	srv := &http.Server{
		Addr:    ":8080",
		Handler: apiServer.Router(),
	}

	// Канал для сигналов
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	// Запуск сервера в отдельной горутине
	go func() {
		fmt.Println("Server start on localhost:8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	// Ожидание Ctrl+C
	<-stop
	fmt.Println("Завершение работы сервера...")

	// Контекст с таймаутом на graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка завершения сервера: %v", err)
	}

	fmt.Println("Server localhost:8080 stop")
}
