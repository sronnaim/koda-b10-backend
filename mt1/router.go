package mt1

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func loginHandler(ctx *gin.Context) {
	var u User

	if err := ctx.ShouldBindBodyWithJSON(&u); err != nil {
		log.Println(err.Error())
		RespondWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := validateEmail(u.Email); err != nil {
		RespondWithError(ctx, http.StatusBadRequest, "broken request payload")
		return
	}

	foundUser := getUser(u.Email)

	if foundUser == nil {
		RespondWithError(ctx, http.StatusNotFound, "user not found")
		return
	}

	if u.Password != foundUser.Password {
		RespondWithError(ctx, http.StatusUnauthorized, "invalid credentials")
		return
	}

	RespondWithPayload(ctx, http.StatusOK, gin.H{
		"email": u.Email,
	})
}

func registerHandler(ctx *gin.Context) {
	var u User

	if err := ctx.ShouldBindBodyWithJSON(&u); err != nil {
		log.Println(err.Error())
		RespondWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	if err := validateEmail(u.Email); err != nil {
		RespondWithError(ctx, http.StatusBadRequest, "broken request payload")
		return
	}

	foundUser := getUser(u.Email)

	if foundUser != nil {
		RespondWithError(ctx, http.StatusConflict, "email already registered")
		return
	}

	RespondWithPayload(ctx, http.StatusOK, gin.H{
		"email": u.Email,
	})

}

func NewRouter() *gin.Engine {
	r := gin.Default()

	r.POST("/login", loginHandler)

	r.POST("/register", registerHandler)

	return r
}
