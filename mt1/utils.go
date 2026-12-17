package mt1

import "github.com/gin-gonic/gin"

func RespondWithError(ctx *gin.Context, code int, msg string) {
	ctx.JSON(code, gin.H{
		"success": false,
		"error":   msg,
	})
}

func RespondWithPayload(ctx *gin.Context, code int, payload gin.H) {
	ctx.JSON(code, gin.H{
		"success": true,
		"data":    payload,
	})
}
