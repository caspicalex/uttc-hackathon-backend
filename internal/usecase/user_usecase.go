package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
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

type UserService interface {
	RegisterUserUsecase(context.Context, model.User) (string, error)
	LoginUserUsecase(context.Context, string, string) (model.User, error)
	CreateSessionUsecase(context.Context, string) (string, error)
	AuthenticateUserUsecase(context.Context, string) (model.User, error)
}

type userUsecase struct {
	repository dao.UserRepository
}

func NewUserService(repo dao.UserRepository) UserService {
	return &userUsecase{repository: repo}
}

func (s *userUsecase) RegisterUserUsecase(ctx context.Context, user model.User) (string, error) {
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
	if err := s.repository.RegisterDAO(ctx, user); err != nil {
		return "", err
	}
	return user.ID, nil
}

func (s *userUsecase) LoginUserUsecase(ctx context.Context, email, password string) (model.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := s.repository.FindByEmailDAO(ctx, email)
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

func (s *userUsecase) CreateSessionUsecase(ctx context.Context, userID string) (string, error) {
	var randomToken [32]byte
	if _, err := rand.Read(randomToken[:]); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	token := hex.EncodeToString(randomToken[:])
	tokenHash := sha256.Sum256([]byte(token))
	if err := s.repository.CreateSessionDAO(ctx, hex.EncodeToString(tokenHash[:]), userID, time.Now().Add(7*24*time.Hour)); err != nil {
		return "", err
	}
	return token, nil
}

func (s *userUsecase) AuthenticateUserUsecase(ctx context.Context, token string) (model.User, error) {
	if token == "" {
		return model.User{}, model.ErrUnauthorized
	}
	tokenHash := sha256.Sum256([]byte(token))
	user, err := s.repository.FindBySessionHashDAO(ctx, hex.EncodeToString(tokenHash[:]))
	if err != nil {
		return model.User{}, err
	}
	return user.Public(), nil
}
