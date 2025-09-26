package postges_test

import (
	"Comments/pkg/postges"
	"fmt"
	"testing"
)

func TestStorage_AddComment(t *testing.T) {
	db, err := postges.New("postgres://postgres:12345@127.0.0.1:5432/Comments")
	if err != nil {
		t.Errorf("Ошибка подключения к БД: %v", err)
	}
	comment := postges.Comment{
		Content:     "First",
		PubTime:     1,
		Author:      "Me",
		IdPost:      1,
		IdParentCom: nil,
	}
	err = db.AddComment(comment, "green")
	if err != nil {
		t.Errorf("Ошибка добавления поста: %v", err)
	}
}

func TestStorage_GetComm(t *testing.T) {
	db, err := postges.New("postgres://postgres:12345@127.0.0.1:5432/Comments")
	if err != nil {
		t.Errorf("Ошибка подключения к БД: %v", err)
	}
	comment := postges.Comment{
		Content:     "First",
		PubTime:     1,
		Author:      "Me",
		IdPost:      1,
		IdParentCom: nil,
	}
	err = db.AddComment(comment, "green")
	if err != nil {
		t.Errorf("Ошибка добавления поста: %v", err)
	}
	allComments, err := db.GetComm(1)
	if err != nil {
		t.Errorf("Ошибка получения данных: %v", err)
	}
	if len(allComments) == 0 {
		t.Errorf("Ошибка. Ожидали %d, получили %d", 1, len(allComments))
	}
	fmt.Println(allComments)
}
