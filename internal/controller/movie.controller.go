package controller

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/sronnaim/koda-b10-backend/internal/dto"
	"github.com/sronnaim/koda-b10-backend/internal/service"
	response "github.com/sronnaim/koda-b10-backend/internal/utils"
)

type MovieController struct {
	ms *service.MovieService
}

func NewMovieController(ms *service.MovieService) *MovieController {
	return &MovieController{
		ms: ms,
	}
}

func (mc *MovieController) MoviesGETHandler(ctx *gin.Context) {
	var q dto.GetMoviesQuery
	err := ctx.ShouldBindQuery(&q)
	if err != nil {
		log.Println(err.Error())
		response.RespondWithError(ctx, http.StatusBadRequest, "invalid queries")
		return
	}

	movies, err := mc.ms.FindMany(ctx.Request.Context(), q)

	if err != nil {
		response.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.RespondWithData(ctx, http.StatusOK, "OK", movies)
}

func (mc *MovieController) MoviesIDGETHandler(ctx *gin.Context) {
	pid := ctx.Param("id")
	id, err := strconv.ParseInt(pid, 10, 32)
	if err != nil {
		log.Println(err.Error())
		response.RespondWithError(ctx, http.StatusBadRequest, "invalid movie id")
		return
	}
	movie, err := mc.ms.GetByID(ctx.Request.Context(), int(id))

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			response.RespondWithError(ctx, http.StatusNotFound, "movie not found")
		}

		response.RespondWithError(ctx, http.StatusNotFound, err.Error())
		return
	}

	response.RespondWithData(ctx, http.StatusOK, "OK", movie)
}

func (mc *MovieController) MoviesIDPATCHHandler(ctx *gin.Context) {
	pid := ctx.Param("id")
	id, err := strconv.ParseInt(pid, 10, 32)
	if err != nil {
		log.Println(err.Error())
		response.RespondWithError(ctx, http.StatusBadRequest, "invalid movie id")
		return
	}

	var mu dto.UpdateMovieBody
	err = ctx.ShouldBindBodyWithJSON(&mu)
	log.Println(mu)
	if err != nil {
		log.Println(err.Error())
		response.RespondWithError(ctx, http.StatusBadRequest, "bad update request")
		return
	}

	nrow, err := mc.ms.UpdateOne(ctx.Request.Context(), int(id), mu)

	if nrow == 0 {
		response.RespondWithError(ctx, http.StatusNotFound, "movie does not exist")
		return
	}

	if err != nil {
		response.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.RespondWithData(ctx, http.StatusOK, "OK", id)
}

func (mc *MovieController) MoviesPOSTHandler(ctx *gin.Context) {
	var m dto.CreateMovieBody
	if err := ctx.ShouldBindBodyWithJSON(&m); err != nil {
		log.Println(err)
		response.RespondWithError(ctx, http.StatusBadRequest, "broken data")
		return
	}

	mr, err := mc.ms.AddOne(ctx.Request.Context(), m)

	if err != nil {
		response.RespondWithError(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.RespondWithData(ctx, http.StatusCreated, "OK", mr)
}
