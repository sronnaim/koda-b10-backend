package router

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/koda-b10-backend/internal/repo"
)

func NewAppRouter(dbconn *pgxpool.Pool) *gin.Engine {
	r := gin.Default()
	ur := repo.NewUserRepo()

	initMovieRouter(r, dbconn)
	initUserRouter(r, ur)
	initAuthRouter(r, ur)

	return r
}
