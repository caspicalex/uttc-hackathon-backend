package usecase

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"golang.org/x/crypto/bcrypt"
	"uttc/hackathon/internal/dao"
	"uttc/hackathon/internal/model"
)

func RegisterUserUsecase(db *sql.DB, user model.User) (string, error) {
	user.Username = strings.TrimSpace(user.Username)
	user.Email = strings.ToLower(strings.TrimSpace(user.Email))
	for _, field := range []string{"username", "email", "password"} {
		if err := user.Validate(field); err != nil {
			return "", fmt.Errorf("%w: %s", model.ErrInvalid, err)
		}
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	user.ID = ulid.Make().String()
	user.PasswordHash = passwordHash
	if err := dao.RegisterUserDAO(db, user); err != nil {
		return "", err
	}
	return user.ID, nil
}

func LoginUserUsecase(db *sql.DB, email, password string) (model.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := dao.GetUserByEmailDAO(db, email)
	if errors.Is(err, model.ErrNotFound) {
		return model.User{}, model.ErrUnauthorized
	}
	if err != nil {
		return model.User{}, err
	}
	if bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)) != nil {
		return model.User{}, model.ErrUnauthorized
	}
	return user.Public(), nil
}

func CreateSessionUsecase(db *sql.DB, userID string) (string, error) {
	var randomToken [32]byte
	if _, err := rand.Read(randomToken[:]); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	token := hex.EncodeToString(randomToken[:])
	tokenHash := sha256.Sum256([]byte(token))
	if err := dao.CreateSessionDAO(db, hex.EncodeToString(tokenHash[:]), userID, time.Now().Add(7*24*time.Hour)); err != nil {
		return "", err
	}
	return token, nil
}

func AuthenticateUserUsecase(db *sql.DB, token string) (model.User, error) {
	if token == "" {
		return model.User{}, model.ErrUnauthorized
	}
	tokenHash := sha256.Sum256([]byte(token))
	user, err := dao.GetUserBySessionHashDAO(db, hex.EncodeToString(tokenHash[:]))
	if err != nil {
		return model.User{}, err
	}
	return user.Public(), nil
}
