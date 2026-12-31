-- name: GetMovie :one
SELECT
  movies.name,
  movies.year,
  movies.url,
  json_group_array(genres.name)
FROM movies
JOIN movies_genres AS mg ON movies.id = mg.movie_id
JOIN genres ON genres.id = mg.genre_id
WHERE movies.name = ?
GROUP BY movies.id;
