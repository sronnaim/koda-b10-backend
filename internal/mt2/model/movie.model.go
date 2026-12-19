package model

import "time"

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
