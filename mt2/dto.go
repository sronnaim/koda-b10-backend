package mt2

import (
	"time"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Success bool   `json:"success"`
	Msg     string `json:"message"`
	Data    any    `json:"data"`
}

type MoviesQuery struct {
	Title *string `form:"title"`
	Genre *int    `form:"genre"`
}

type CreateMovieRequest struct {
	Title       string    `json:"title" db:"title"`
	ReleaseDate time.Time `json:"releaseDate" db:"release_date"`
	Rating      float32   `json:"rating" db:"rating"`
	DirectorID  int       `json:"directorId" db:"director_id"`
	GenreID     int       `json:"genreId" db:"genre_id"`
}

type CreateMovieResponse struct {
	CreateMovieRequest
	ID int `json:"id" db:"id"`
}

type UpdateMovieRequest struct {
	Title       *string    `json:"title" db:"title"`
	ReleaseDate *time.Time `json:"releaseDate" db:"release_date"`
	Rating      *float32   `json:"rating" db:"rating"`
	DirectorID  *int       `json:"directorId" db:"director_id"`
	GenreID     *int       `json:"genreId" db:"genre_id"`
}

func RespondWithData(ctx *gin.Context, code int, msg string, data any) {
	ctx.JSON(code, Response{
		Success: true,
		Msg:     msg,
		Data:    data,
	})
}

func RespondWithError(ctx *gin.Context, code int, msg string) {
	ctx.JSON(code, Response{
		Success: false,
		Msg:     msg,
	})
}
