package rss

import (
	"testing"
)

func TestRSS_GetNews(t *testing.T) {
	rss := New()
	dates, err := rss.GetNews("https://habr.com/ru/rss/hub/go/all/?fl=ru")
	if err != nil {
		t.Errorf("Ошибка получения данных")
	}
	if len(dates.Item) == 0 {
		t.Errorf("Ожидался не 0")
	}
}
