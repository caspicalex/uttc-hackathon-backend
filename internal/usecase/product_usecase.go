package usecase

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"uttc/hackathon/internal/dao"
	"uttc/hackathon/internal/model"
)

func ListProductsUsecase(db *sql.DB) ([]model.Product, error) {
	return dao.ListProductsDAO(db)
}

func GetProductUsecase(db *sql.DB, productID string) (model.Product, error) {
	return dao.GetProductDAO(db, productID)
}

func ListMyProductsUsecase(db *sql.DB, sellerID string) ([]model.Product, error) {
	return dao.ListSellerProductsDAO(db, sellerID)
}

func ListMyPurchasesUsecase(db *sql.DB, buyerID string) ([]model.Product, error) {
	return dao.ListBuyerPurchasesDAO(db, buyerID)
}

func CreateProductUsecase(db *sql.DB, item model.Product) (model.Product, error) {
	item.Title = strings.TrimSpace(item.Title)
	item.Description = strings.TrimSpace(item.Description)
	item.Category = strings.TrimSpace(item.Category)
	if item.Title == "" || len(item.Title) > 255 ||
		item.Description == "" || len(item.Description) > 2000 ||
		item.Category == "" || len(item.Category) > 100 ||
		len(item.Quality) > 30 || len(item.ImagePath) > 2048 || item.Price <= 0 ||
		(item.LengthMM != nil && *item.LengthMM <= 0) ||
		(item.WidthMM != nil && *item.WidthMM <= 0) {
		return model.Product{}, model.ErrInvalid
	}
	item.ID = ulid.Make().String()
	item.SoldStatus = "available"
	item.CreatedAt = time.Now().UTC()
	if err := dao.CreateProductDAO(db, item); err != nil {
		return model.Product{}, fmt.Errorf("create product: %w", err)
	}
	return item, nil
}

func PurchaseProductUsecase(db *sql.DB, productID, buyerID string) (model.Product, error) {
	return dao.PurchaseProductDAO(
		db,
		ulid.Make().String(),
		ulid.Make().String(),
		productID,
		buyerID,
	)
}
