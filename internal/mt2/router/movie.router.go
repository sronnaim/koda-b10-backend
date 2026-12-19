package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/controller"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/middleware"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/repo"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/service"
)

func InitMovieController(r *gin.Engine, pool *pgxpool.Pool) {
	mr := repo.NewMovieRepo(pool)
	ms := service.NewMovieService(mr)
	mc := controller.NewMovieController(ms)

	mg := r.Group("/movies")
	mg.GET("/", mc.MoviesGETHandler)
	mg.POST("/", middleware.RequirePermission(), mc.MoviesPOSTHandler)
	mg.GET("/:id", mc.MoviesIDGETHandler)
	mg.PATCH("/:id", middleware.RequirePermission(), mc.MoviesIDPATCHHandler)
}
