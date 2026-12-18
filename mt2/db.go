package mt2

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Movie struct {
	ID          int       `db:"id" json:"id"`
	Title       string    `db:"title" json:"title"`
	ReleaseDate time.Time `db:"release_date" json:"releaseDate"`
	Rating      float32   `db:"rating" json:"rating"`
	Director    Director  `json:"director"`
	Genre       string    `db:"genre" json:"genre"`
	Actors      []Actor   `json:"actors"`
}

type Actor struct {
	ID        int    `db:"id" json:"id"`
	FirstName string `db:"first_name" json:"firstName"`
	LastName  string `db:"last_name" json:"lastName"`
}

type Director struct {
	ID        int    `db:"id" json:"id"`
	FirstName string `db:"first_name" json:"firstName"`
	LastName  string `db:"last_name" json:"lastName"`
}

type MovieDB struct {
	pool *pgxpool.Pool
}

func NewMovieDB(dburl string) (*MovieDB, error) {
	pool, err := pgxpool.New(context.Background(), dburl)

	if err != nil {
		return nil, err
	}

	return &MovieDB{
		pool: pool,
	}, nil
}

func (db *MovieDB) FindByID(ctx context.Context, id int) (Movie, error) {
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

	var m Movie
	row := db.pool.QueryRow(ctx, sql, id)

	err := row.Scan(&m.ID, &m.Title, &m.ReleaseDate, &m.Rating, &m.Director, &m.Genre, &m.Actors)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Movie{}, err
		}

		log.Println(err.Error())
		return Movie{}, errors.New("internal server error")
	}

	return m, nil
}

func (db *MovieDB) Find(ctx context.Context, q MoviesQuery) ([]Movie, error) {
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
	var ms []Movie

	rows, err := db.pool.Query(ctx, sql, q.Title, q.Genre)

	if err != nil {
		log.Println(err.Error())
		return nil, errors.New("internal server error")
	}

	for rows.Next() {
		var m Movie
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

func (db *MovieDB) Create(ctx context.Context, m CreateMovieRequest) (CreateMovieResponse, error) {
	sql := `
		INSERT INTO
			movies (
				title,
				release_date,
				rating,
				director_id,
				genre_id
			)
		VALUES ($1, $2, $3, $4, $5) RETURNING id,
			title,
			release_date,
			rating,
			director_id,
			genre_id
	`

	var mr CreateMovieResponse
	row := db.pool.QueryRow(ctx, sql, m.Title, m.ReleaseDate, m.Rating, m.DirectorID, m.GenreID)

	if err := row.Scan(&mr.ID, &mr.Title, &mr.ReleaseDate, &mr.Rating, &mr.DirectorID, &mr.GenreID); err != nil {
		log.Println(err.Error())
		return CreateMovieResponse{}, errors.New("internal server error")
	}

	return mr, nil
}

func (db *MovieDB) Update(ctx context.Context, id int, mu UpdateMovieRequest) (int, error) {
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

func (db *MovieDB) Close() {
	db.pool.Close()
}
