-- name: CreateUser :one
INSERT INTO users (name, password)
VALUES (?, ?)
RETURNING id, name;
