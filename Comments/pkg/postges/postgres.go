package postges

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Структура комментария
type Comment struct {
	Id          int    `json:"id"`
	Content     string `json:"content"`
	PubTime     int64  `json:"pubTime"`
	Author      string `json:"author"`
	IdPost      int    `json:"idPost"`
	IdParentCom *int   `json:"idParentCom"`
}

// Структура коментариев
type PostComments struct {
	Com     Comment
	NextCom []*PostComments
}

// Хранилище
type Storage struct {
	Db *pgxpool.Pool
}

// Инициализация и подключение к БД
func New(dsn string) (Storage, error) {
	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return Storage{}, err
	}
	return Storage{Db: db}, nil
}

// Добавление комментария
func (s *Storage) AddComment(comment Comment, flag string) error {

	//Время добавления
	comment.PubTime = time.Now().Unix()

	//Добавление коментария в БД
	_, err := s.Db.Exec(context.Background(), `
	INSERT INTO comments (content,pubTime,author,idPost,idParentCom,flag) VALUES ($1,$2,$3,$4,$5,$6)
	`, comment.Content, comment.PubTime, comment.Author, comment.IdPost, comment.IdParentCom, flag)
	if err != nil {
		return err
	}
	return nil
}

// Выбор коментариев из БД
func (s *Storage) GetComm(id int) ([]*PostComments, error) {
	raws, err := s.Db.Query(context.Background(), `SELECT id,content,pubTime,author,idPost,idParentCom FROM comments WHERE idPost=$1 AND flag='green'`, id)
	if err != nil {
		return []*PostComments{}, err
	}

	var comments []Comment
	for raws.Next() {
		var c Comment
		err = raws.Scan(
			&c.Id,
			&c.Content,
			&c.PubTime,
			&c.Author,
			&c.IdPost,
			&c.IdParentCom,
		)
		if err != nil {
			return []*PostComments{}, err
		}
		comments = append(comments, c)
	}

	return buildCommentsTree(comments), nil
}

// Построение дерева комментариев
func buildCommentsTree(comments []Comment) []*PostComments {
	// Создание мапы для быстрого доступа к узлам, где ключ ID комментария
	nodes := make(map[int]*PostComments)

	roots := []*PostComments{}

	//Инициализация узлов
	for _, c := range comments {
		nodes[c.Id] = &PostComments{
			Com:     c,
			NextCom: []*PostComments{},
		}
	}

	//Установление связей между родителями и потомками
	for _, c := range comments {
		if c.IdParentCom == nil {
			//Корневой коментарий
			roots = append(roots, nodes[c.Id])
		} else {
			//Комментарий-потомок(ответный)
			parentCom := nodes[*c.IdParentCom]
			parentCom.NextCom = append(parentCom.NextCom, nodes[c.Id])
		}
	}
	return roots
}
