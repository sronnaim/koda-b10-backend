package repo

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/koda-b10-backend/internal/dto"
	"github.com/sronnaim/koda-b10-backend/internal/model"
)

type MovieRepo struct {
	pool *pgxpool.Pool
}

func NewMovieRepo(pool *pgxpool.Pool) *MovieRepo {
	return &MovieRepo{
		pool: pool,
	}
}

func (mr *MovieRepo) Find(ctx context.Context, q dto.GetMoviesQuery) ([]model.MovieWithRelations, error) {
	sql := `
		SELECT
			m.id as movie_id,
			m.title AS movie_title,
			m.release_date,
			m.rating,
			m.director_id,
			d.first_name AS director_first_name,
			d.last_name AS director_last_name,
			m.genre_id,
			g.name AS genre_name,
			ma.actor_id AS actor_id,
			a.first_name AS actor_first_name,
			a.last_name AS actor_last_name,
			ma.role
		FROM
			movies m
			JOIN directors d ON d.id = m.director_id
			JOIN genres g ON g.id = m.genre_id
			JOIN movies_actors ma ON ma.movie_id = m.id
			JOIN actors a ON a.id = ma.actor_id
		WHERE (
				CAST($1 AS INT) IS NULL OR m.id = $1
			)
			AND (
				CAST($2 AS TEXT) IS NULL
				OR LOWER(m.title) LIKE '%' || LOWER($2) || '%'
			)
			AND (
				CAST($3 AS TEXT) IS NULL
				OR CAST($3 AS INT) = g.id
			)
		ORDER BY m.id ASC
	`
	rows, err := mr.pool.Query(ctx, sql, q.Title, q.Genre)

	if err != nil {
		log.Println(err.Error())
		return nil, errors.New("internal server error")
	}

	defer rows.Close()

	var ms []model.MovieWithRelations

	for rows.Next() {
		var m model.MovieWithRelations
		dest := []any{&m.MovieID, &m.MovieTitle, &m.ReleaseDate, &m.Rating, &m.DirectorID, &m.DirectorFirstName, &m.DirectorLastName, &m.GenreID, &m.GenreName, &m.ActorID, &m.ActorFirstName, &m.ActorLastName, &m.ActorRole}
		err := rows.Scan(dest)

		if err != nil {
			log.Println(err.Error())
			return nil, errors.New("internal server error")
		}

		ms = append(ms, m)
	}

	if err := rows.Err(); err != nil {
		log.Println("rows error:", err)
		return nil, errors.New("internal server error")
	}

	return ms, nil
}

func (mr *MovieRepo) FindByID(ctx context.Context, id int) ([]model.MovieWithRelations, error) {
	sql := `
		WITH
			movie AS (
				SELECT
					id AS movie_id,
					title AS movie_title,
					release_date,
					rating,
					director_id,
					genre_id
				FROM movies
				WHERE
					id = $1
			)
		SELECT
			m.movie_id,
			m.movie_title,
			m.release_date,
			m.rating,
			m.director_id,
			d.first_name AS director_first_name,
			d.last_name AS director_last_name,
			m.genre_id,
			g.name AS genre_name,
			ma.actor_id AS actor_id,
			a.first_name AS actor_first_name,
			a.last_name AS actor_last_name,
			ma.role
		FROM
			movie m
			JOIN directors d ON d.id = m.director_id
			JOIN genres g ON g.id = m.genre_id
			JOIN movies_actors ma ON ma.movie_id = m.movie_id
			JOIN actors a ON a.id = ma.actor_id
	`

	rows, err := mr.pool.Query(ctx, sql, id)

	if err != nil {
		log.Println(err.Error())
		return nil, errors.New("internal server error")
	}

	defer rows.Close()

	var ms []model.MovieWithRelations

	for rows.Next() {
		var m model.MovieWithRelations
		dest := []any{&m.MovieID, &m.MovieTitle, &m.ReleaseDate, &m.Rating, &m.DirectorID, &m.DirectorFirstName, &m.DirectorLastName, &m.GenreID, &m.GenreName, &m.ActorID, &m.ActorFirstName, &m.ActorLastName, &m.ActorRole}
		err := rows.Scan(dest...)

		if err != nil {
			log.Println(err.Error())
			return nil, errors.New("internal server error")
		}

		ms = append(ms, m)
	}

	if err := rows.Err(); err != nil {
		log.Println("rows error:", err)
		return nil, errors.New("internal server error")
	}

	return ms, nil
}

func (db *MovieRepo) Create(ctx context.Context, m dto.CreateMovieBody) (int, error) {
	sql := `
		INSERT INTO
			movies (
				title,
				release_date,
				rating,
				director_id,
				genre_id
			)
		VALUES ($1, $2, $3, $4, $5) RETURNING id
	`

	row := db.pool.QueryRow(ctx, sql, m.Title, m.ReleaseDate, m.Rating, m.DirectorID, m.GenreID)

	var id int
	if err := row.Scan(&id); err != nil {
		log.Println(err.Error())
		return id, errors.New("internal server error")
	}

	return id, nil
}

func (db *MovieRepo) Update(ctx context.Context, id int, mu dto.UpdateMovieBody) (int, error) {
	sql := `
		UPDATE movies m
		SET
			title = COALESCE($2, m.title),
			rating = COALESCE($3, m.rating),
			release_date = COALESCE($4, m.release_date),
			director_id = COALESCE($5, m.director_id),
			genre_id = COALESCE($6, m.genre_id)
		WHERE
			m.id = $1
	`

	tag, err := db.pool.Exec(ctx, sql, id, &mu.Title, &mu.Rating, &mu.ReleaseDate, &mu.DirectorID, &mu.GenreID)

	if err != nil {
		log.Println(err)
		return 0, errors.New("internal server error")
	}

	if tag.RowsAffected() == 0 {
		return 0, nil
	}

	return id, nil
}
