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

	r.POST("/movies", func(ctx *gin.Context) {
		var m CreateMovieRequest
		if err := ctx.ShouldBindBodyWithJSON(&m); err != nil {
			log.Println(err)
			RespondWithError(ctx, http.StatusBadRequest, "broken data")
			return
		}

		mr, err := db.Create(ctx, m)

		if err != nil {
			RespondWithError(ctx, http.StatusInternalServerError, err.Error())
			return
		}

		RespondWithData(ctx, http.StatusCreated, "OK", mr)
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

	r.PATCH("/movies/:id", func(ctx *gin.Context) {
		pid := ctx.Param("id")
		id, err := strconv.ParseInt(pid, 10, 32)
		if err != nil {
			log.Println(err.Error())
			RespondWithError(ctx, http.StatusBadRequest, "invalid movie id")
			return
		}

		var mu UpdateMovieRequest
		err = ctx.ShouldBindBodyWithJSON(&mu)
		log.Println(mu)
		if err != nil {
			log.Println(err.Error())
			RespondWithError(ctx, http.StatusBadRequest, "bad update request")
			return
		}

		nrow, err := db.Update(ctx, int(id), mu)

		if nrow == 0 {
			RespondWithError(ctx, http.StatusNotFound, "movie does not exist")
			return
		}

		if err != nil {
			RespondWithError(ctx, http.StatusInternalServerError, err.Error())
			return
		}

		RespondWithData(ctx, http.StatusOK, "OK", id)
	})

	return r, db, nil
}
