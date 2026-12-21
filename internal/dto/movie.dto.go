package dto

import (
	"time"
)

type Movie struct {
	ID          int                  `json:"id"`
	Title       string               `json:"title"`
	Rating      float32              `json:"rating"`
	ReleaseDate time.Time            `json:"releaseDate"`
	Genre       Genre                `json:"genre"`
	Director    Director             `json:"director"`
	Actors      []ActorWithMovieRole `json:"actors"`
}

type Director struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type Actor struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type ActorWithMovieRole struct {
	Actor
	ActorRole string `json:"role"`
}

type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type GetMoviesQuery struct {
	Title *string `form:"q"`
	Genre *int    `form:"genre"`
}

type CreateMovieBody struct {
	Title       string    `json:"title" binding:"required"`
	Rating      float32   `json:"rating" binding:"required,gte=0,lte=10"`
	ReleaseDate time.Time `json:"releaseDate" binding:"required"`
	DirectorID  int       `json:"directorId" binding:"required"`
	GenreID     int       `json:"genreId" binding:"required"`
}

type UpdateMovieBody struct {
	Title       *string    `json:"title"`
	Rating      *float32   `json:"rating" binding:"gte=0,lte=10"`
	ReleaseDate *time.Time `json:"releaseDate"`
	DirectorID  *int       `json:"directorId"`
	GenreID     *int       `json:"genreId"`
}
