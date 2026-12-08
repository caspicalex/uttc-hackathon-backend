package model

import (
	"errors"
	"strings"
)

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	Password     string `json:"-"`
	PasswordHash []byte `json:"-"`
}

func (u User) Validate(field string) error {
	switch field {
	case "username":
		if strings.TrimSpace(u.Username) == "" || len([]rune(u.Username)) > 100 {
			return errors.New("invalid username")
		}
	case "email":
		email := strings.TrimSpace(u.Email)
		if email == "" || !strings.Contains(email, "@") || len(email) > 255 {
			return errors.New("invalid email")
		}
	case "password":
		if len(u.Password) < 8 || len(u.Password) > 72 {
			return errors.New("invalid password")
		}
	default:
		return errors.New("unknown validation field")
	}
	return nil
}

func (u User) Public() User {
	u.Password = ""
	u.PasswordHash = nil
	return u
}
