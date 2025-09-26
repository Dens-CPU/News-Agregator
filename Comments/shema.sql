-- Active: 1747844755736@@127.0.0.1@5432@Comments

DROP TABLE IF EXISTS comments;

CREATE TABLE comments(
    id SERIAL PRIMARY KEY,
    content TEXT NOT NULL,
    pubTime BIGINT,
    author name NOT NULL,
    idPost INT NOT NULL,
    idParentCom INT NULL REFERENCES comments(id), 
    flag TEXT NOT NULL
);
