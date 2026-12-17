package mt1

import (
	"errors"
	"log"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

type User struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func validateEmail(e string) error {
	matched, err := regexp.MatchString(`^([\w-]+(?:\.[\w-]+)*)@(\w+\.\w+(?:\.\w+)?)$`, e)
	if err != nil {
		return err
	}

	if !matched {
		return errors.New("invalid email")
	}

	return nil
}

func getUser(email string) *User {
	users := []User{
		{
			Email:    "john@example.com",
			Password: "secret",
		},
	}

	idx := slices.IndexFunc(users, func(u User) bool {
		return u.Email == strings.TrimSpace(strings.ToLower(email))
	})

	if idx == -1 {
		return nil
	}

	return &users[idx]
}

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
