package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	r "github.com/sronnaim/koda-b10-backend/internal/utils/response"
)

func RequireHello() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		hAuth := ctx.GetHeader("Authorization")
		if hAuth != "hello" {
			r.RespondWithError(ctx, http.StatusForbidden, "unauthorized")
			ctx.Abort()
		}
		ctx.Next()
	}
}
