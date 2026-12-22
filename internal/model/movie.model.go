package model

import "time"

type Movie struct {
	MovieID     int       `db:"movie_id"`
	MovieTitle  string    `db:"movie_title"`
	ReleaseDate time.Time `db:"release_date"`
	Rating      float32   `db:"rating"`
}

type Actor struct {
	ActorID        *int    `db:"actor_id"`
	ActorFirstName *string `db:"actor_first_name"`
	ActorLastName  *string `db:"actor_last_name"`
}

type Genre struct {
	GenreID   int    `db:"genre_id"`
	GenreName string `db:"genre_name"`
}

type Director struct {
	DirectorID        int    `db:"director_id"`
	DirectorFirstName string `db:"director_first_name"`
	DirectorLastName  string `db:"director_last_name"`
}

type MovieWithRelations struct {
	Movie
	Actor
	ActorRole *string `db:"role"`
	Genre
	Director
}
