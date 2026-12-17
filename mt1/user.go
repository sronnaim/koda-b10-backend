package mt1

import (
	"errors"
	"regexp"
	"slices"
	"strings"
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
