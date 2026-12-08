package usecase

import (
	"database/sql"
	"errors"
	"testing"

	"uttc/hackathon/internal/model"
)

func TestRegisterUserRejectsInvalidInputBeforeDatabaseAccess(t *testing.T) {
	_, err := RegisterUserUsecase((*sql.DB)(nil), model.User{})
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("RegisterUserUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestCreateProductRejectsInvalidInputBeforeDatabaseAccess(t *testing.T) {
	_, err := CreateProductUsecase((*sql.DB)(nil), model.Product{})
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("CreateProductUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestSendMessageRejectsEmptyTextBeforeDatabaseAccess(t *testing.T) {
	_, err := SendMessageUsecase((*sql.DB)(nil), "conversation", "sender", "  ")
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("SendMessageUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}
