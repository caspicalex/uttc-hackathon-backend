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
	UpdateAvatarUsecase(context.Context, string, string) error
	GetShippingAddressUsecase(context.Context, string) (model.ShippingAddress, error)
	SaveShippingAddressUsecase(context.Context, string, model.ShippingAddress) error
	GetReadReceiptsEnabledUsecase(context.Context, string) (bool, error)
	UpdateReadReceiptsEnabledUsecase(context.Context, string, bool) error
	GetUserPreferencesUsecase(context.Context, string) (model.UserPreferences, error)
	UpdateUserPreferencesUsecase(context.Context, string, model.UserPreferences) (model.UserPreferences, error)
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
		if err := user.ValidateUserData(field); err != nil {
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

func (s *userUsecase) UpdateAvatarUsecase(ctx context.Context, userID, avatarData string) error {
	if err := model.ValidateAvatarData(avatarData); err != nil {
		return fmt.Errorf("%w: %s", model.ErrInvalid, err)
	}
	if err := s.repository.UpdateAvatarDAO(ctx, userID, avatarData); err != nil {
		return fmt.Errorf("update user avatar: %w", err)
	}
	return nil
}

func (s *userUsecase) GetShippingAddressUsecase(ctx context.Context, userID string) (model.ShippingAddress, error) {
	address, err := s.repository.GetShippingAddressDAO(ctx, userID)
	if err != nil {
		return model.ShippingAddress{}, fmt.Errorf("get shipping address: %w", err)
	}
	return address, nil
}

func (s *userUsecase) SaveShippingAddressUsecase(ctx context.Context, userID string, address model.ShippingAddress) error {
	address.RecipientName = strings.TrimSpace(address.RecipientName)
	address.PostalCode = strings.TrimSpace(address.PostalCode)
	address.Prefecture = strings.TrimSpace(address.Prefecture)
	address.City = strings.TrimSpace(address.City)
	address.AddressLine1 = strings.TrimSpace(address.AddressLine1)
	address.AddressLine2 = strings.TrimSpace(address.AddressLine2)
	address.PhoneNumber = strings.TrimSpace(address.PhoneNumber)
	if err := address.Validate(); err != nil {
		return fmt.Errorf("%w: %s", model.ErrInvalid, err)
	}
	if err := s.repository.SaveShippingAddressDAO(ctx, userID, address); err != nil {
		return fmt.Errorf("save shipping address: %w", err)
	}
	return nil
}


func (s *userUsecase) GetReadReceiptsEnabledUsecase(ctx context.Context, userID string) (bool, error) {
	return s.repository.GetReadReceiptsEnabledDAO(ctx, userID)
}

func (s *userUsecase) UpdateReadReceiptsEnabledUsecase(ctx context.Context, userID string, enabled bool) error {
	return s.repository.UpdateReadReceiptsEnabledDAO(ctx, userID, enabled)
}

func (s *userUsecase) GetUserPreferencesUsecase(ctx context.Context, userID string) (model.UserPreferences, error) {
	return s.repository.GetUserPreferencesDAO(ctx, userID)
}

func (s *userUsecase) UpdateUserPreferencesUsecase(ctx context.Context, userID string, prefs model.UserPreferences) (model.UserPreferences, error) {
	if err := prefs.Validate(); err != nil {
		return model.UserPreferences{}, fmt.Errorf("%w: %s", model.ErrInvalid, err)
	}
	if err := s.repository.UpdateUserPreferencesDAO(ctx, userID, prefs); err != nil {
		return model.UserPreferences{}, err
	}
	return prefs, nil
}
