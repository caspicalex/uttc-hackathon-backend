package usecase

import (
	"context"

	"github.com/oklog/ulid/v2"
	"uttc/hackathon/internal/dao"
	"uttc/hackathon/internal/model"
)

type PurchaseService interface {
	PurchaseProductUsecase(context.Context, string, string) (model.Product, error)
}

type purchaseUsecase struct {
	repository dao.PurchaseRepository
}

func NewPurchaseService(repo dao.PurchaseRepository) PurchaseService {
	return &purchaseUsecase{repository: repo}
}

func (s *purchaseUsecase) PurchaseProductUsecase(
	ctx context.Context,
	productID, buyerID string,
) (model.Product, error) {
	return s.repository.PurchaseDAO(
		ctx,
		ulid.Make().String(),
		ulid.Make().String(),
		productID,
		buyerID,
	)
}
