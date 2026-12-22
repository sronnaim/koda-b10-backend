package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sronnaim/koda-b10-backend/internal/controller"
	"github.com/sronnaim/koda-b10-backend/internal/middleware"
	"github.com/sronnaim/koda-b10-backend/internal/repo"
	"github.com/sronnaim/koda-b10-backend/internal/service"
)

func initUserRouter(r *gin.Engine, ur *repo.UserRepo) {
	us := service.NewUserService(ur)
	uc := controller.NewUserController(us)

	g := r.Group("/users")
	g.Use(middleware.RequireHello())
	g.GET("", uc.UsersGETHandler)
	g.POST("", uc.UsersPOSTHandler)
	g.GET("/:id", uc.UsersIDGETHandler)
	g.PATCH("/:id", uc.UsersIDPATCHHandler)
	g.DELETE("/:id", uc.UsersIDDELHandler)
}
