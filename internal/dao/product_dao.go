package dao

import (
	"database/sql"
	"errors"
	"fmt"

	"uttc/hackathon/internal/model"
)

const productColumns = `
	i.id, i.title, i.price, i.details, i.category, i.quality, i.sold_status,
	i.seller_id, seller.username,
	COALESCE((SELECT image_path FROM item_images
	WHERE item_id = i.id ORDER BY display_order, created_at LIMIT 1), ''),
	i.length_mm, i.width_mm, COALESCE(p.buyer_id, ''), i.created_at`

const productJoins = `
	JOIN users seller ON seller.id = i.seller_id
	LEFT JOIN purchases p ON p.item_id = i.id`

type rowScanner interface {
	Scan(...any) error
}

func scanProduct(row rowScanner) (model.Product, error) {
	var item model.Product
	var lengthMM, widthMM sql.NullFloat64
	err := row.Scan(
		&item.ID, &item.Title, &item.Description, &item.Price, &item.Category,
		&item.Quality, &item.SoldStatus, &item.SellerID, &item.SellerUsername,
		&item.ImagePath, &lengthMM, &widthMM, &item.BuyerID, &item.CreatedAt,
	)
	if err != nil {
		return model.Product{}, err
	}
	if lengthMM.Valid {
		item.LengthMM = &lengthMM.Float64
	}
	if widthMM.Valid {
		item.WidthMM = &widthMM.Float64
	}
	return item, nil
}

func CreateProductDAO(db *sql.DB, item model.Product) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin create product: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`INSERT INTO items (id, seller_id, title, details, price, category, quality, sold_status, length_mm, width_mm)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.SellerID, item.Title, item.Description, item.Price, item.Category,
		item.Quality, item.SoldStatus, item.LengthMM, item.WidthMM,
	)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}
	if item.ImagePath != "" {
		imageID := newID()
		_, err = tx.Exec(
			`INSERT INTO item_images (id, item_id, image_path, display_order)
			VALUES (?, ?, ?, 0)`,
			imageID, item.ID, item.ImagePath,
		)
		if err != nil {
			return fmt.Errorf("insert product image: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create product: %w", err)
	}
	return nil
}

func ListProductsDAO(db *sql.DB) ([]model.Product, error) {
	rows, err := db.Query(
		`SELECT ` + productColumns + ` FROM items i ` +
		productJoins + ` WHERE i.sold_status = 'available'
		ORDER BY i.created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()
	return collectProducts(rows)
}

func GetProductDAO(db *sql.DB, productID string) (model.Product, error) {
	item, err := scanProduct(db.QueryRow(
		`SELECT `+ productColumns + ` FROM items i ` +
		productJoins + ` WHERE i.id = ?`,
		productID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, model.ErrNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("get product: %w", err)
	}
	return item, nil
}

func ListSellerProductsDAO(db *sql.DB, sellerID string) ([]model.Product, error) {
	rows, err := db.Query(
		`SELECT `+ productColumns + ` FROM items i ` +
		productJoins + ` WHERE i.seller_id = ?
		ORDER BY i.created_at DESC`,
		sellerID,
	)
	if err != nil {
		return nil, fmt.Errorf("list seller products: %w", err)
	}
	defer rows.Close()
	return collectProducts(rows)
}

func ListBuyerPurchasesDAO(db *sql.DB, buyerID string) ([]model.Product, error) {
	rows, err := db.Query(
		`SELECT `+ productColumns + ` FROM items i ` +
		productJoins + `
		JOIN purchases buyer_purchase ON buyer_purchase.item_id = i.id
		WHERE buyer_purchase.buyer_id = ?
		ORDER BY buyer_purchase.created_at DESC`,
		buyerID,
	)
	if err != nil {
		return nil, fmt.Errorf("list buyer purchases: %w", err)
	}
	defer rows.Close()
	return collectProducts(rows)
}

func collectProducts(rows *sql.Rows) ([]model.Product, error) {
	items := make([]model.Product, 0)
	for rows.Next() {
		item, err := scanProduct(rows)
		if err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}
	return items, nil
}
