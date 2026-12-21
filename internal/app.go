package app

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/koda-b10-backend/internal/config"
	"github.com/sronnaim/koda-b10-backend/internal/router"
)

type App struct {
	r  *gin.Engine
	db *pgxpool.Pool
}

func NewApp() (*App, error) {
	db, err := config.DbConn()
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}

	r := router.NewAppRouter(db)

	return &App{
		r:  r,
		db: db,
	}, nil
}

func (app *App) Run() {
	defer app.db.Close()
	app.r.Run()
}
