package mt2

import "github.com/gin-gonic/gin"

type Response struct {
	Success bool   `json:"success"`
	Msg     string `json:"message"`
	Data    any    `json:"data"`
}

type MoviesQuery struct {
	Title *string `form:"title"`
	Genre *int    `form:"genre"`
}

func RespondWithData(ctx *gin.Context, code int, msg string, data any) {
	ctx.JSON(code, Response{
		Success: true,
		Msg:     msg,
		Data:    data,
	})
}

func RespondWithError(ctx *gin.Context, code int, msg string) {
	ctx.JSON(code, Response{
		Success: false,
		Msg:     msg,
	})
}
