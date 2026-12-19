package mt2

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/config"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/router"
)

type App struct {
	r  *gin.Engine
	db *pgxpool.Pool
}

func NewApp() (*App, error) {
	db, err := config.NewDB("postgresql://yusron:secret@localhost:5444/mydb")
	if err != nil {
		log.Println(err.Error())
		return nil, err
	}

	r := gin.Default()

	router.InitMovieController(r, db)
	return &App{
		r:  r,
		db: db,
	}, nil
}

func (app *App) Run() {
	app.r.Run()
}

func (app *App) Close() {
	app.db.Close()
}
