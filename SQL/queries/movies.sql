-- name: GetMovies :many
SELECT
  movies.name,
  movies.year,
  json_group_array(genres.name)
FROM movies
JOIN movies_genres AS mg ON movies.id = mg.movie_id
JOIN genres ON genres.id = mg.genre_id
GROUP BY movies.id;
