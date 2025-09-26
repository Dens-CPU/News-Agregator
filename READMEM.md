### News Agregator

News Agregator - это микросервисное приложение, написанное на языке Golang для получения последних новостей из RSS-лет новостей и оставления комментариев к ним. В данном приложении используются несколько сервисов:
- APIGetway
- Сервис сбора новосей;
- Сервис комментариев;
- Сервис цензурирования комментариев.

#### Установка 

##### Клонирование объекта
```shell
git clone https://github.com/Dens-CPU/NewsAgregator
cd NewsAgregator
```
##### Установка зависимостей
После клонирования пакета в прилодении требуется установить или обновить зависимости.
```shell
go mod tidy
```
##### Настройка приложения
Сервисы RSS-News и Comments используют переменные окружения DB_DSN, которые хранятся в файле .env в папке cmd. Эти переменные определяют подключение к базам данных:
RSS-News → MongoDB
Comments → PostgreSQL

Пример .env:

```env
# PostgreSQL для Comments
DB_DSN=postgres://postgres:password@host.docker.internal:5432/Comments

# MongoDB для RSS-News
DB_DSN=mongodb://127.0.0.1:27017/
```
Для PostgreSQL нужно создать таблицу comments по схеме из файла schema.sql:
```sql
CREATE TABLE comments(
    id SERIAL PRIMARY KEY,
    content TEXT NOT NULL,
    pubTime BIGINT,
    author TEXT NOT NULL,
    idPost INT NOT NULL,
    idParentCom INT NULL REFERENCES comments(id), 
    flag TEXT NOT NULL
);
```

#### Локальный запуск
Запуск API Gateway:
```
go run ./cmd/getway.go
```
В отдельном терминале запустить остальные сервисы (RSS-News, Comments, Moderation):
Далее через другой терминал запустить другие сервисы. Исполнительные файлы находятся в каждом пакете в папке `cmd`

```shell
go run ./cmd/rss-news.go
go run ./cmd/comments.go
go run ./cmd/moderation.go
```
После запуска сервисов приложение доступно по адресу:

Список последних новостей:
```bash
http://localhost:8080/news
```

Детальная новость с комментариями:
```bash
http://localhost:8080/news/{id}
```
