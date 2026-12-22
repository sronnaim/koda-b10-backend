package controller

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/koda-b10-backend/internal/apierror"
	"github.com/sronnaim/koda-b10-backend/internal/dto"
	"github.com/sronnaim/koda-b10-backend/internal/service"
	r "github.com/sronnaim/koda-b10-backend/internal/utils/response"
	"github.com/sronnaim/koda-b10-backend/pkg/a2id"
)

type UserController struct {
	us service.UserService
}

func NewUserController(us service.UserService) UserController {
	return UserController{
		us: us,
	}
}

func (uc UserController) UsersGETHandler(ctx *gin.Context) {
	users := uc.us.GetUsers()

	r.RespondWithData(ctx, http.StatusOK, "ok", users)
}

func (uc UserController) UsersIDGETHandler(ctx *gin.Context) {
	id := ctx.Param("id")

	u, err := uc.us.GetUserByID(id)

	if err != nil {
		if errors.Is(err, apierror.ErrUserNotFound) {
			r.RespondWithError(ctx, http.StatusNotFound, "user not found")
			return
		}

		log.Println(err.Error())
		r.RespondWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", u)
}

func (uc UserController) UsersIDDELHandler(ctx *gin.Context) {
	id := ctx.Param("id")

	err := uc.us.DeleteUser(id)

	if err != nil {
		if errors.Is(err, apierror.ErrUserNotFound) {
			r.RespondWithError(ctx, http.StatusNotFound, "user not found")
			return
		}

		log.Println(err.Error())
		r.RespondWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", nil)
}

func (uc UserController) UsersPOSTHandler(ctx *gin.Context) {
	var u dto.CreateUserBody
	err := ctx.ShouldBindBodyWithJSON(&u)

	if err != nil {
		if errors.Is(err, apierror.ErrValidationError) {
			r.RespondWithError(ctx, http.StatusBadRequest, "invalid register data")
			return
		}

		log.Println(err.Error())
		r.RespondWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	id, err := uc.us.RegisterUser(u, a2id.NewRecommendedHashConfig())

	if err != nil {
		if errors.Is(err, apierror.ErrDuplicateEmail) {
			r.RespondWithError(ctx, http.StatusConflict, "email already used")
			return
		}

		log.Println(err.Error())
		r.RespondWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	r.RespondWithData(ctx, http.StatusCreated, "user created", id)
}

func (uc UserController) UsersIDPATCHHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	var up dto.UpdateUserBody
	err := ctx.ShouldBindBodyWithJSON(&up)

	if err != nil {
		if errors.Is(err, apierror.ErrValidationError) {
			r.RespondWithError(ctx, http.StatusBadRequest, "invalid update body")
			return
		}

		log.Println(err.Error())
		r.RespondWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	err = uc.us.UpdateUser(id, up)

	if err != nil {
		if errors.Is(err, apierror.ErrUserNotFound) {
			r.RespondWithError(ctx, http.StatusNotFound, "user doesn't exist")
			return
		}

		log.Println(err.Error())
		r.RespondWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "user updated", id)
}
