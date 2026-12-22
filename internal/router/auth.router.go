package router

import (
	"github.com/gin-gonic/gin"
	"github.com/sronnaim/koda-b10-backend/internal/controller"
	"github.com/sronnaim/koda-b10-backend/internal/repo"
	"github.com/sronnaim/koda-b10-backend/internal/service"
)

func initAuthRouter(r *gin.Engine, ur *repo.UserRepo) {
	as := service.NewAuthService(ur)
	ac := controller.NewAuthController(as)

	g := r.Group("/auth")

	g.POST("/new", ac.LoginHandler)
}
