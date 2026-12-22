package service

import (
	"github.com/sronnaim/koda-b10-backend/internal/apierror"
	"github.com/sronnaim/koda-b10-backend/internal/dto"
	"github.com/sronnaim/koda-b10-backend/internal/model"
	"github.com/sronnaim/koda-b10-backend/internal/repo"
	"github.com/sronnaim/koda-b10-backend/pkg/a2id"
)

type UserService struct {
	ur *repo.UserRepo
}

func NewUserService(ur *repo.UserRepo) UserService {
	return UserService{
		ur: ur,
	}
}

func (us UserService) GetUsers() []dto.User {
	users := us.ur.Find()
	dus := make([]dto.User, 0, len(users))
	for _, mu := range users {
		dus = append(dus, toUserDTO(mu))
	}

	return dus
}

func (us UserService) GetUserByID(id string) (dto.User, error) {
	mu := us.ur.FindByID(id)

	if mu.ID == "" {
		return dto.User{}, apierror.ErrUserNotFound
	}

	return toUserDTO(mu), nil
}

func (us UserService) RegisterUser(u dto.CreateUserBody, hc *a2id.HashConfig) (string, error) {
	exs := us.ur.FindByEmail(u.Email)

	if exs.ID != "" {
		return "", apierror.ErrDuplicateEmail
	}

	u.Password = hc.GenHash(u.Password)

	return us.ur.Create(u), nil
}

func (us UserService) DeleteUser(id string) error {
	mu := us.ur.FindByID(id)

	if mu.ID == "" {
		return apierror.ErrUserNotFound
	}

	us.ur.Delete(id)

	return nil
}

func (us UserService) UpdateUser(id string, up dto.UpdateUserBody) error {
	u := us.ur.Update(id, up)

	if u.ID == "" {
		return apierror.ErrUserNotFound
	}

	return nil
}

func toUserDTO(mu model.User) (du dto.User) {
	du.ID = mu.ID
	du.Email = mu.Email
	du.FullName = mu.FullName

	return du
}
