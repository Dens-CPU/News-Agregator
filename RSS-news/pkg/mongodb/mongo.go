package mongodb

import (
	"RSS-news/pkg/rss"
	"context"
	"math"
	"regexp"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Структура поста
type Post struct {
	Id      int    `bson:"id"`
	Title   string `bson:"title"`
	Content string `bson:"content"`
	PubTime int64  `bson:"pubtime"`
	Link    string `bson:"link"`
}

// Объект статаей с пагинацией
type PaginatedPosts struct {
	Posts           []Post `json:"posts"`
	Page            int    `json:"page"`
	NumbersPage     int    `json:"numbersPage"`
	NumbersElements int    `json:"numbersElements"`
}

// ID для БД
var id int

// CheckMap для проверки на повторяющиеся посты
var CheckMap = make(map[string]bool)

// Клиент MongoDB
type MongoDB struct {
	Client *mongo.Client
}

// Конструктор для подключения к БД
func New(dsn string) (*MongoDB, error) {
	mongoOpt := options.Client().ApplyURI(dsn)
	client, err := mongo.Connect(context.Background(), mongoOpt)
	if err != nil {
		return nil, err
	}

	//Проверка связи с БД
	err = client.Ping(context.Background(), nil)
	if err != nil {
		return nil, err
	}
	return &MongoDB{Client: client}, nil
}

// Занесение в мапу новостей из БД
// При перезапуске сервера добавляет в мапу новости, чтобы избежать пдублирования данных
func (m *MongoDB) CheckBd() error {
	collection := m.Client.Database("RSS-News").Collection("News")
	filtr := bson.D{}
	cur, err := collection.Find(context.Background(), filtr)
	if err != nil {
		return err
	}
	for cur.Next(context.Background()) {
		var p Post
		err = cur.Decode(&p)
		if err != nil {
			return err
		}
		CheckMap[p.Title] = true
	}
	return nil
}

// Парсинг даты публикации
func parsePubDate(raw string) (int64, error) {
	layouts := []string{time.RFC1123Z, time.RFC1123}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.Unix(), nil
		}
	}
	return 0, nil
}

// Добавление новостей в БД
func (m *MongoDB) AddPosts(news []rss.XML) error {
	collection := m.Client.Database("RSS-News").Collection("News")
	posts := make([]interface{}, 0, len(news))
	for _, post := range news {
		if CheckMap[post.Title] {
			continue
		}
		pubDate, err := parsePubDate(post.PubTime)
		if err != nil {
			return err
		}
		p := Post{
			Id:      id,
			Title:   post.Title,
			Content: post.Content,
			PubTime: pubDate,
			Link:    post.Link,
		}
		posts = append(posts, p)
		id++
		CheckMap[p.Title] = true
	}
	_, err := collection.InsertMany(context.Background(), posts)
	if err != nil {
		return err
	}
	return nil
}

// Получение постов из БД
func (m *MongoDB) GetPosts(titleParam string, pageParam string) (PaginatedPosts, error) {
	var pages PaginatedPosts
	pages.NumbersElements = 5 // Количестов элементов на станице

	if pageParam == "" {
		pages.Page = 1 //Если параметр страницы не передан, то вывести все статьи на первой странице
	} else {
		page, err := strconv.Atoi(pageParam)
		if err != nil || page < 1 {
			pages.Page = 1
		}
		pages.Page = page
	}

	collection := m.Client.Database("RSS-News").Collection("News")

	//Фильтр поиска
	filtr := bson.M{}

	if titleParam != "" {
		//Создание фильтра для поиска строки
		titleParam = regexp.QuoteMeta(titleParam)
		filtr = bson.M{
			"title": bson.M{
				"$regex":   titleParam,
				"$options": "i",
			},
		}
	}

	//Подсчет количества документов удовлетворяющих фильтру
	count, err := collection.CountDocuments(context.Background(), filtr)
	if err != nil {
		return PaginatedPosts{}, err
	}

	if count == 0 {
		return PaginatedPosts{[]Post{}, 1, 1, pages.NumbersElements}, err
	}

	//Подсчет количества страниц
	pages.NumbersPage = int(math.Ceil(float64(count) / float64(pages.NumbersElements)))

	//Коррекция по страницам
	if pages.NumbersPage < pages.Page {
		pages.Page = pages.NumbersPage
	}

	//Опции выборки статей
	skip := int64((pages.Page - 1) * pages.NumbersElements)
	limit := int64(pages.NumbersElements)
	findOptions := options.Find().SetSkip(skip).SetLimit(limit)

	cur, err := collection.Find(context.Background(), filtr, findOptions)
	if err != nil {
		return PaginatedPosts{}, err
	}
	defer cur.Close(context.Background())

	var posts []Post
	if err = cur.All(context.Background(), &posts); err != nil {
		return PaginatedPosts{}, err
	}
	result := PaginatedPosts{
		Posts:           posts,
		Page:            pages.Page,
		NumbersPage:     pages.NumbersPage,
		NumbersElements: pages.NumbersElements,
	}
	return result, nil
}

// Получнение новости по ID
func (m *MongoDB) FullDetailedNews(id int) (Post, error) {
	collection := m.Client.Database("RSS-News").Collection("News")

	//Фильтр посика
	filtr := bson.D{{Key: "id", Value: id}}
	cur := collection.FindOne(context.Background(), filtr)

	var p Post
	err := cur.Decode(&p)
	if err != nil {
		return Post{}, err
	}
	return p, nil
}
