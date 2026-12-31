-- name: CreateUser :one
INSERT INTO users (name, password)
VALUES (?, ?)
RETURNING id, name;

-- name: GetUser :one
SELECT
  id,
  name
FROM users
WHERE upper(name) = upper(@username);
