package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	r "github.com/sronnaim/koda-b10-backend/internal/utils/response"
)

func RequirePermission() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		xp := ctx.Request.Header.Get("x-permission")
		if xp != "manage" {
			r.RespondWithError(ctx, http.StatusUnauthorized, "unauthenticated")
			ctx.Abort()
		}
		ctx.Next()
	}
}
