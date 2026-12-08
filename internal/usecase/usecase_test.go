package usecase

import (
	"context"
	"errors"
	"testing"

	"uttc/hackathon/internal/model"
)

func TestRegisterUserRejectsInvalidInputBeforeDatabaseAccess(t *testing.T) {
	_, err := NewUserService(nil).RegisterUserUsecase(context.Background(), model.User{})
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("RegisterUserUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestCreateProductRejectsInvalidInputBeforeDatabaseAccess(t *testing.T) {
	_, err := NewProductService(nil).CreateProductUsecase(context.Background(), model.Product{})
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("CreateProductUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestSendMessageRejectsEmptyTextBeforeDatabaseAccess(t *testing.T) {
	_, err := NewMessageService(nil).SendMessageUsecase(context.Background(), "conversation", "sender", "  ")
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("SendMessageUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}

func TestCreateProductRejectsUnknownStatusBeforeDatabaseAccess(t *testing.T) {
	item := model.Product{
		Title:       "Item",
		Description: "Description",
		Price:       100,
		Category:    "sample",
		SoldStatus:  model.ItemStatus("unknown"),
	}
	_, err := NewProductService(nil).CreateProductUsecase(context.Background(), item)
	if !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("CreateProductUsecase error = %v, want %v", err, model.ErrInvalid)
	}
}
