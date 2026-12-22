package router

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/koda-b10-backend/internal/middleware"
	"github.com/sronnaim/koda-b10-backend/internal/repo"
)

func NewAppRouter(dbconn *pgxpool.Pool) *gin.Engine {
	r := gin.Default()
	ur := repo.NewUserRepo()
	confGlobalCors := middleware.CorsConfig{
		AllowedOrigins: getAllowedOrigins(),
		AllowedMethods: []string{http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodPost, http.MethodDelete},
		AllowedHeaders: []string{"Authorization", "x-permission", "Content-Type"},
	}

	r.Use(middleware.Cors(confGlobalCors))
	initMovieRouter(r, dbconn)
	initUserRouter(r, ur)
	initAuthRouter(r, ur)

	return r
}

func getAllowedOrigins() []string {
	allowedOrigins := strings.Split(os.Getenv("ALLOWED_ORIGINS"), " ")

	if len(allowedOrigins) == 0 {
		log.Fatalln("ALLOWED_ORIGINS required")
	}

	return allowedOrigins
}
