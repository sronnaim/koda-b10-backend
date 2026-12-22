package repo

import (
	"time"
	"uuid"

	"github.com/sronnaim/koda-b10-backend/internal/dto"
	"github.com/sronnaim/koda-b10-backend/internal/model"
)

type UserRepo struct {
	users map[string]model.User
}

func NewUserRepo() *UserRepo {
	return &UserRepo{
		users: make(map[string]model.User),
	}
}

func (ur *UserRepo) Create(u dto.CreateUserBody) string {
	id := uuid.NewV4().String()
	ur.users[id] = model.User{
		ID:           id,
		Email:        u.Email,
		PasswordHash: u.Password,
		FullName:     u.FullName,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	return id
}

func (ur *UserRepo) Find() []model.User {
	us := make([]model.User, 0, len(ur.users))

	for _, u := range ur.users {
		us = append(us, u)
	}

	return us
}

func (ur *UserRepo) FindByID(id string) model.User {
	u, ok := ur.users[id]

	if !ok {
		return model.User{}
	}

	return u
}

func (ur *UserRepo) FindByEmail(email string) model.User {
	for _, u := range ur.users {
		if u.Email == email {
			return u
		}
	}

	return model.User{}
}

func (ur *UserRepo) Update(id string, up dto.UpdateUserBody) model.User {
	u, ok := ur.users[id]

	if !ok {
		return model.User{}
	}

	if up.Email != nil {
		u.Email = *up.Email
	}

	if up.FullName != nil {
		u.FullName = *up.FullName
	}

	u.UpdatedAt = time.Now()

	ur.users[id] = u

	return u
}

func (ur *UserRepo) Delete(id string) {
	delete(ur.users, id)
}
