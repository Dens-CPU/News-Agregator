package mongodb

import (
	"RSS-news/pkg/rss"
	"fmt"
	"testing"
)

func TestMongoDB_GetPosts(t *testing.T) {
	mongo, err := New("mongodb://127.0.0.1:27017/")
	if err != nil {
		t.Error("Ошибка подключения к БД")
	}
	news := []rss.XML{
		{
			Title:   "First post",
			Content: "Hello",
			PubTime: "1",
			Link:    "hello",
		},
		{
			Title:   "Second post",
			Content: "world!",
			PubTime: "2",
			Link:    "world",
		},
	}
	err = mongo.AddPosts(news)
	if err != nil {
		t.Error("Не удалось добавить данные в БД")
	}
	result, err := mongo.GetPosts("Second", "10")
	if err != nil {
		t.Error("Ошибка получения данных из ДБ")
	}
	if result.Posts == nil {
		t.Error("Нет данных")
	}
}

func TestMongoDB_FullDetailedNews(t *testing.T) {
	mongo, err := New("mongodb://127.0.0.1:27017/")
	if err != nil {
		t.Error("Ошибка подключения к БД", err)
	}
	var news Post
	news, err = mongo.FullDetailedNews(1)
	if err != nil {
		t.Errorf("Ошибка получения детальной новости:%v", err)
	}
	fmt.Println(news)
}
