package service

import (
	"errors"
	"log"

	"github.com/sronnaim/koda-b10-backend/internal/apierror"
	"github.com/sronnaim/koda-b10-backend/internal/dto"
	"github.com/sronnaim/koda-b10-backend/internal/repo"
	"github.com/sronnaim/koda-b10-backend/pkg/a2id"
)

type AuthService struct {
	ur *repo.UserRepo
}

func NewAuthService(ur *repo.UserRepo) AuthService {
	return AuthService{
		ur: ur,
	}
}

func (as AuthService) Login(cr dto.LoginBody, ch *a2id.HashConfig) (dto.User, error) {
	u := as.ur.FindByEmail(cr.Email)
	if u.ID == "" {
		return dto.User{}, apierror.ErrUserNotFound
	}

	err := ch.ComparePwd(u.PasswordHash, cr.Password)

	if err != nil {
		log.Println(err.Error())
		if errors.Is(err, a2id.ErrMismatchedHash) {
			return dto.User{}, err
		}

		return dto.User{}, errors.New("internal server error")
	}

	return dto.User{
		ID:       u.ID,
		Email:    u.Email,
		FullName: u.FullName,
	}, nil
}
