package main

import (
	"RSS-news/pkg/api"
	"RSS-news/pkg/mongodb"
	"RSS-news/pkg/rss"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/joho/godotenv"
)

// Структура кофиг файла
type Config struct {
	Rss            []string `json:"rss"`
	Request_period int      `json:"request_period"`
}

func main() {

	//Канал для новостей
	var NewsChan = make(chan []rss.XML, 10)

	//Канал для ошибок
	var ErrorChan = make(chan error, 10)

	//Обработка конфиг файла
	file, err := os.ReadFile("./config.json")
	if err != nil {
		log.Fatal("Ошибка прочтения файла:", err)
	}
	var config Config
	err = json.Unmarshal(file, &config)
	if err != nil {
		log.Fatal("Ошибка парсинга конфиг файла:", err)
	}

	//Подгрузка переменной окружения из файла .env
	err = godotenv.Load()
	if err != nil {
		log.Fatal("Файл .env не найден")
	}
	//Инициализая БД MongoDB
	dsn := os.Getenv("DB_DSN")
	db, err := mongodb.New(dsn)
	if err != nil {
		log.Fatal("Ошибка подключения к БД", err)
	}
	log.Println("Подключение к БД успешно")
	defer db.Client.Disconnect(context.Background())

	err = db.CheckBd()
	if err != nil {
		log.Fatal("Ошибка добавления данных в мапу", err)
	}
	//Инициализациия RSS
	rss := rss.New()

	//Инициализация API
	api := api.New(db)

	var wg sync.WaitGroup
	//Запуск RSS горутин
	for _, URL := range config.Rss {
		wg.Add(1)
		go func(URL string) {
			defer wg.Done()
			for {

				//Получение статей
				dates, err := rss.GetNews(URL)
				if err != nil {
					ErrorChan <- err
				}
				NewsChan <- dates.Item
				time.Sleep(time.Duration(config.Request_period) * time.Second)
			}
		}(URL)
	}

	//Запуск обработчика ошибок
	wg.Add(1)
	go func() {
		defer wg.Done()

		for {
			select {
			case err := <-ErrorChan:
				log.Println(err)
			default:
				<-time.After(5 * time.Second)
			}
		}
	}()

	//Добавление статей в БД
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case dates := <-NewsChan:
				db.AddPosts(dates)
			default:
				<-time.After(5 * time.Second)
			}
		}
	}()
	//Запуск сервера http
	//Создание конфигурации сервера
	srv := &http.Server{
		Addr:    ":88",
		Handler: api.Router(),
	}

	//Канал для остановки работы сервера
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	//Запуск сервера
	go func() {
		fmt.Println("Server start on localhost:88")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Ошибка работы сервера:", err)
		}
	}()

	//Ожидание Ctr+C
	<-stop

	fmt.Println("Ожидание завершения работы сервера")

	//Создание контекста для корректого завершения всех соединений
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Ошибка завершения работы сервера")
	}
	fmt.Println("Server stop on localhost:88")
}
