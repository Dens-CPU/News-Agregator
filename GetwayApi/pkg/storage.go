package pkg

// Структура коментария по запросу GET
type Comment struct {
	Com     CommentData `json:"com"`
	NextCom []Comment   `json:"nextCom"`
}

// Структура коментария по запросу POST
type CommentData struct {
	Id          int    `json:"id"`
	Content     string `json:"content"`
	PubTime     int64  `json:"pubTime"`
	IdPost      int    `json:"idPost"`
	IdParentCom *int   `json:"idParentCom"`
}

// NewsFullDetailed
type NewsFullDetailed struct {
	Id       int
	Title    string
	Content  string
	PubTime  int64
	Comments []Comment
}

// NewsShortDetailed
// Структура поста
type Post struct {
	Id      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	PubTime int64  `json:"pubtime"`
	Link    string `json:"link"`
}

// Объект статаей с пагинацией
type PaginatedPosts struct {
	Posts           []Post `json:"posts"`
	Page            int    `json:"page"`
	NumbersPage     int    `json:"numbersPage"`
	NumbersElements int    `json:"numbersElements"`
}
