package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	response "github.com/sronnaim/koda-b10-backend/internal/utils"
)

func RequirePermission() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		xp := ctx.Request.Header.Get("x-permission")
		if xp != "manage" {
			response.RespondWithError(ctx, http.StatusUnauthorized, "unauthenticated")
			ctx.Abort()
		}
		ctx.Next()
	}
}
