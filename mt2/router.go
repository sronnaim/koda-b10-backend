package mt2

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

const MOVIE_DB_URL string = "postgresql://yusron:secret@localhost:5444/mydb"

func NewRouter() (*gin.Engine, *MovieDB, error) {
	db, err := NewMovieDB(MOVIE_DB_URL)

	if err != nil {
		return nil, nil, err
	}

	r := gin.Default()

	r.GET("/movies", func(ctx *gin.Context) {
		var q MoviesQuery
		err := ctx.ShouldBindQuery(&q)
		if err != nil {
			log.Println(err.Error())
			RespondWithError(ctx, http.StatusBadRequest, "invalid queries")
			return
		}

		movies, err := db.Find(ctx, q)

		if err != nil {
			RespondWithError(ctx, http.StatusInternalServerError, err.Error())
			return
		}

		RespondWithData(ctx, http.StatusOK, "OK", movies)
	})

	r.GET("/movies/:id", func(ctx *gin.Context) {
		pid := ctx.Param("id")
		id, err := strconv.ParseInt(pid, 10, 32)
		if err != nil {
			log.Println(err.Error())
			RespondWithError(ctx, http.StatusBadRequest, "invalid movie id")
			return
		}
		movie, err := db.FindByID(ctx, int(id))

		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				RespondWithError(ctx, http.StatusNotFound, "movie not found")
			}

			RespondWithError(ctx, http.StatusNotFound, err.Error())
			return
		}

		RespondWithData(ctx, http.StatusOK, "OK", movie)
	})

	return r, db, nil
}
