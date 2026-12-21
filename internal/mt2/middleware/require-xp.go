package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/koda-b10-backend/internal/mt2/utils"
)

func RequirePermission() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		xp := ctx.Request.Header.Get("x-permission")
		if xp != "manage" {
			utils.RespondWithError(ctx, http.StatusUnauthorized, "unauthenticated")
			ctx.Abort()
		}
		ctx.Next()
	}
}
