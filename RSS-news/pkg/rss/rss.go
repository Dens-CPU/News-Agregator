package rss

import (
	"encoding/xml"
	"io"
	"net/http"
	"strings"

	"golang.org/x/net/html"
)

// Структура RSS
type RSS struct {
	Channel Channel `xml:"channel"`
}

type Channel struct {
	Item []XML `xml:"item"`
}

// Структура XML документа
type XML struct {
	Title   string `xml:"title"`
	Content string `xml:"description"`
	PubTime string `xml:"pubDate"`
	Link    string `xml:"link"`
}

// Конструктор RSS
func New() *RSS {
	return &RSS{Channel: Channel{Item: make([]XML, 0)}}
}

func (rss *RSS) GetNews(URL string) (Channel, error) {
	//Получение XML файла по URL
	resp, err := http.Get(URL)
	if err != nil {
		return Channel{}, err
	}
	//Прочтение XML-файла
	bytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return Channel{}, err
	}
	defer resp.Body.Close()

	//Парсинг данных
	var news RSS
	err = xml.Unmarshal(bytes, &news)
	if err != nil {
		return Channel{}, err
	}
	for i := 0; i < len(news.Channel.Item); i++ {
		news.Channel.Item[i].Content = extractText(news.Channel.Item[i].Content)
	}
	return news.Channel, nil
}

// HTML-парсер
func extractText(str string) string {
	// Сначала заменяем escape-последовательности
	str = strings.ReplaceAll(str, `\u003c`, "<")
	str = strings.ReplaceAll(str, `\u003e`, ">")
	str = strings.ReplaceAll(str, `\u0026amp;`, "&")

	doc, err := html.Parse(strings.NewReader(str))
	if err != nil {
		return str
	}

	var f func(*html.Node) string
	f = func(n *html.Node) string {
		if n.Type == html.TextNode {
			return n.Data
		}
		if n.Type == html.ElementNode && (n.Data == "code" || n.Data == "script" || n.Data == "style") {
			return ""
		}
		var res string
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			res += f(c)
		}
		return res
	}

	return strings.TrimSpace(f(doc))
}
