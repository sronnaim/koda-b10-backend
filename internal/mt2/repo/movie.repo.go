package repo

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/dto"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/model"
)

type MovieRepo struct {
	pool *pgxpool.Pool
}

func NewMovieRepo(pool *pgxpool.Pool) *MovieRepo {
	return &MovieRepo{
		pool: pool,
	}
}

func (mr *MovieRepo) Find(ctx context.Context, q dto.MoviesQuery) ([]model.Movie, error) {
	sql := `
		WITH
			movie_actors AS (
				SELECT ma.movie_id, JSONB_AGG (
						JSONB_BUILD_OBJECT (
							'id', a.id, 'firstName', a.first_name, 'lastName', a.last_name
						)
					) AS actors
				FROM movies_actors ma
					JOIN actors a ON ma.actor_id = a.id
				GROUP BY
					ma.movie_id
			)
		SELECT
			m.id,
			m.title,
			m.release_date,
			m.rating,
			JSONB_BUILD_OBJECT (
				'id',
				d.id,
				'firstName',
				d.first_name,
				'lastName',
				d.last_name
			) AS director,
			g.name AS genre,
			ma.actors
		FROM
			movies m
			JOIN directors d ON d.id = m.director_id
			JOIN genres g ON g.id = m.genre_id
			JOIN movie_actors ma ON ma.movie_id = m.id
		WHERE
			(CAST($1 AS TEXT) IS NULL OR LOWER(m.title) LIKE '%' || LOWER($1) || '%')
			AND (CAST($2 AS TEXT) IS NULL OR CAST($2 AS INT) = g.id)
	`
	var ms []model.Movie

	rows, err := mr.pool.Query(ctx, sql, q.Title, q.Genre)

	if err != nil {
		log.Println(err.Error())
		return nil, errors.New("internal server error")
	}

	defer rows.Close()

	for rows.Next() {
		var m model.Movie
		err := rows.Scan(&m.ID, &m.Title, &m.ReleaseDate, &m.Rating, &m.Director, &m.Genre, &m.Actors)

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

func (mr *MovieRepo) FindByID(ctx context.Context, id int) (model.Movie, error) {
	sql := `
		WITH
			movie_actors AS (
				SELECT ma.movie_id, JSONB_AGG (
						JSONB_BUILD_OBJECT (
							'id', a.id, 'firstName', a.first_name, 'lastName', a.last_name
						)
					) AS actors
				FROM movies_actors ma
					JOIN actors a ON ma.actor_id = a.id
				GROUP BY
					ma.movie_id
			)
		SELECT
			m.id,
			m.title,
			m.release_date,
			m.rating,
			JSONB_BUILD_OBJECT (
				'id',
				d.id,
				'firstName',
				d.first_name,
				'lastName',
				d.last_name
			) AS director,
			g.name AS genre,
			ma.actors
		FROM
			movies m
			JOIN directors d ON d.id = m.director_id
			JOIN genres g ON g.id = m.genre_id
			JOIN movie_actors ma ON ma.movie_id = m.id
		WHERE
			m.id = $1
	`

	var m model.Movie
	row := mr.pool.QueryRow(ctx, sql, id)

	err := row.Scan(&m.ID, &m.Title, &m.ReleaseDate, &m.Rating, &m.Director, &m.Genre, &m.Actors)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Movie{}, err
		}

		log.Println(err.Error())
		return model.Movie{}, errors.New("internal server error")
	}

	return m, nil
}

func (db *MovieRepo) Create(ctx context.Context, m dto.CreateMovieRequest) (int, error) {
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

func (db *MovieRepo) Update(ctx context.Context, id int, mu dto.UpdateMovieRequest) (int, error) {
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
