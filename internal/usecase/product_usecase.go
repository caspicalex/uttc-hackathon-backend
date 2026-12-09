package usecase

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/oklog/ulid/v2"
	"uttc/hackathon/internal/dao"
	"uttc/hackathon/internal/model"
)

type ProductService interface {
	ListProductsUsecase(context.Context) ([]model.Product, error)
	GetProductUsecase(context.Context, string) (model.Product, error)
	ListMyProductsUsecase(context.Context, string) ([]model.Product, error)
	ListMyPurchasesUsecase(context.Context, string) ([]model.Product, error)
	CreateProductUsecase(context.Context, model.Product) (model.Product, error)
}

type productUsecase struct {
	repository dao.ProductRepository
}

func NewProductService(repo dao.ProductRepository) ProductService {
	return &productUsecase{repository: repo}
}

func (s *productUsecase) ListProductsUsecase(ctx context.Context) ([]model.Product, error) {
	return s.repository.ListDAO(ctx)
}

func (s *productUsecase) GetProductUsecase(ctx context.Context, productID string) (model.Product, error) {
	return s.repository.FindByIDDAO(ctx, productID)
}

func (s *productUsecase) ListMyProductsUsecase(ctx context.Context, sellerID string) ([]model.Product, error) {
	return s.repository.ListBySellerDAO(ctx, sellerID)
}

func (s *productUsecase) ListMyPurchasesUsecase(ctx context.Context, buyerID string) ([]model.Product, error) {
	return s.repository.ListPurchasesByBuyerDAO(ctx, buyerID)
}

func (s *productUsecase) CreateProductUsecase(ctx context.Context, item model.Product) (model.Product, error) {
	item.Title = strings.TrimSpace(item.Title)
	item.Description = strings.TrimSpace(item.Description)
	item.Category = strings.TrimSpace(item.Category)
	if item.Title == "" || utf8.RuneCountInString(item.Title) > 255 ||
		item.Description == "" || utf8.RuneCountInString(item.Description) > 2000 ||
		item.Category == "" || utf8.RuneCountInString(item.Category) > 100 ||
		(item.SoldStatus != "" && !item.SoldStatus.Validate()) ||
		utf8.RuneCountInString(item.Quality) > 30 || utf8.RuneCountInString(item.ImagePath) > 2048 || item.Price <= 0 ||
		(item.LengthMM != nil && *item.LengthMM <= 0) ||
		(item.WidthMM != nil && *item.WidthMM <= 0) {
		return model.Product{}, model.ErrInvalid
	}
	item.ID = ulid.Make().String()
	item.SoldStatus = model.ItemStatusAvailable
	item.CreatedAt = time.Now().UTC()
	if err := s.repository.CreateDAO(ctx, item); err != nil {
		return model.Product{}, fmt.Errorf("create product: %w", err)
	}
	return item, nil
}
