package censorship

import (
	"fmt"
	"regexp"
	"strings"
)

// Структура комментария

// Структура комментария
type Comment struct {
	Content string `json:"content"`
}

// Список зацензуренных слов
var CensorWords = []string{"qwerty", "йцукен", "zxcvbnm"}

func Censor(content string) bool {
	pattern := `(^|\s|[[:punct:]])(` + strings.Join(CensorWords, "|") + `)($|\s|[[:punct:]])`
	regexp := regexp.MustCompile(pattern)
	find := regexp.FindAllString(content, -1)
	fmt.Println(len(find))
	return len(find) == 0
}
