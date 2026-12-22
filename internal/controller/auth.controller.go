package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sronnaim/koda-b10-backend/internal/apierror"
	"github.com/sronnaim/koda-b10-backend/internal/dto"
	"github.com/sronnaim/koda-b10-backend/internal/service"
	r "github.com/sronnaim/koda-b10-backend/internal/utils/response"
	"github.com/sronnaim/koda-b10-backend/pkg/a2id"
)

type AuthController struct {
	as service.AuthService
}

func NewAuthController(as service.AuthService) AuthController {
	return AuthController{
		as: as,
	}
}

func (ac AuthController) LoginHandler(ctx *gin.Context) {
	var cr dto.LoginBody

	err := ctx.ShouldBindBodyWithJSON(&cr)

	if err != nil {
		if errors.Is(err, apierror.ErrValidationError) {
			r.RespondWithError(ctx, http.StatusBadRequest, "invalid login credential")
		}
	}

	u, err := ac.as.Login(cr, a2id.NewRecommendedHashConfig())
	if err != nil {
		if errors.Is(err, apierror.ErrUserNotFound) {
			r.RespondWithError(ctx, http.StatusUnauthorized, "user doesn't exist")
			return
		}

		if errors.Is(err, a2id.ErrMismatchedHash) {
			r.RespondWithError(ctx, http.StatusUnauthorized, "invalid credential")
			return
		}

		r.RespondWithError(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	r.RespondWithData(ctx, http.StatusOK, "ok", u)
}
