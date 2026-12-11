package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"uttc/hackathon/internal/model"
)

type rowScanner interface {
	Scan(...any) error
}

func scanProduct(row rowScanner) (model.Product, error) {
	var item model.Product
	var lengthMM, widthMM sql.NullFloat64
	var soldStatus string
	err := row.Scan(
		&item.ID, &item.Title, &item.Description, &item.Price, &item.Category, &item.Subcategory,
		&item.Quality, &soldStatus, &item.SellerID, &item.SellerUsername,
		&item.ImagePath, &lengthMM, &widthMM, &item.BuyerID, &item.CreatedAt,
	)
	if err != nil {
		return model.Product{}, err
	}
	item.SoldStatus = model.ItemStatus(soldStatus)
	if !item.SoldStatus.Validate() {
		return model.Product{}, fmt.Errorf("invalid item sold status %q", soldStatus)
	}
	if lengthMM.Valid {
		item.LengthMM = &lengthMM.Float64
	}
	if widthMM.Valid {
		item.WidthMM = &widthMM.Float64
	}
	if item.ImagePath != "" {
		item.ImagePaths = []string{item.ImagePath}
	}
	return item, nil
}

const productColumns = `
	i.id, i.title, i.details, i.price, i.category, i.subcategory, i.quality, i.sold_status,
	i.seller_id, seller.username,
	COALESCE((SELECT image_path FROM item_images
	WHERE item_id = i.id ORDER BY display_order, created_at LIMIT 1), ''),
	i.length_mm, i.width_mm, COALESCE(p.buyer_id, ''), i.created_at`

const productJoins = `
	JOIN users seller ON seller.id = i.seller_id
	LEFT JOIN purchases p ON p.item_id = i.id`

type ProductRepository interface {
	CreateDAO(context.Context, model.Product) error
	ListDAO(context.Context) ([]model.Product, error)
	FindByIDDAO(context.Context, string) (model.Product, error)
	ListBySellerDAO(context.Context, string) ([]model.Product, error)
	ListPurchasesByBuyerDAO(context.Context, string) ([]model.Product, error)
	ListLikedByUserDAO(context.Context, string) ([]model.Product, error)
	LikeProductDAO(context.Context, string, string) (int, error)
	UnlikeProductDAO(context.Context, string, string) (int, error)
	ListImagePathsDAO(context.Context, string) ([]string, error)
	ListPricesByCategoryDAO(context.Context, string) ([]int, error)
	ListPricesBySubcategoryDAO(context.Context, string, string) ([]int, error)
}

type productDAO struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productDAO{db: db}
}

func (r *productDAO) CreateDAO(ctx context.Context, item model.Product) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create product: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`INSERT INTO items (id, seller_id, title, details, price, category, subcategory, quality, sold_status, length_mm, width_mm)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.SellerID, item.Title, item.Description, item.Price, item.Category, item.Subcategory,
		item.Quality, item.SoldStatus, item.LengthMM, item.WidthMM,
	)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}
	for order, imagePath := range item.ImagePaths {
		_, err = tx.ExecContext(ctx,
			`INSERT INTO item_images (id, item_id, image_path, display_order)
			VALUES (?, ?, ?, ?)`,
			newID(), item.ID, imagePath, order,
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

func (r *productDAO) ListDAO(ctx context.Context) ([]model.Product, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+productColumns+` FROM items i `+
			productJoins+` WHERE i.sold_status = ?
		ORDER BY i.created_at DESC`,
		string(model.ItemStatusAvailable),
	)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()
	return collectProducts(rows)
}

func (r *productDAO) FindByIDDAO(ctx context.Context, productID string) (model.Product, error) {
	item, err := scanProduct(r.db.QueryRowContext(ctx,
		`SELECT `+productColumns+` FROM items i `+
			productJoins+` WHERE i.id = ?`,
		productID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, model.ErrNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("get product: %w", err)
	}
	item.ImagePaths, err = r.ListImagePathsDAO(ctx, productID)
	if err != nil {
		return model.Product{}, err
	}
	return item, nil
}

func (r *productDAO) ListBySellerDAO(ctx context.Context, sellerID string) ([]model.Product, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+productColumns+` FROM items i `+
			productJoins+` WHERE i.seller_id = ?
		ORDER BY i.created_at DESC`,
		sellerID,
	)
	if err != nil {
		return nil, fmt.Errorf("list seller products: %w", err)
	}
	defer rows.Close()
	return collectProducts(rows)
}

func (r *productDAO) ListPurchasesByBuyerDAO(ctx context.Context, buyerID string) ([]model.Product, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+productColumns+` FROM items i `+
			productJoins+`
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

func (r *productDAO) ListLikedByUserDAO(ctx context.Context, userID string) ([]model.Product, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+productColumns+` FROM items i `+
			productJoins+`
		JOIN likes user_like ON user_like.item_id = i.id
		WHERE user_like.user_id = ?
		ORDER BY user_like.created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list liked products: %w", err)
	}
	defer rows.Close()
	return collectProducts(rows)
}

func (r *productDAO) LikeProductDAO(ctx context.Context, userID, productID string) (int, error) {
	var exists int
	err := r.db.QueryRowContext(ctx, `SELECT 1 FROM items WHERE id = ?`, productID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, model.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("check like target item: %w", err)
	}

	_, err = r.db.ExecContext(ctx,
		`INSERT IGNORE INTO likes (user_id, item_id) VALUES (?, ?)`,
		userID, productID,
	)
	if err != nil {
		return 0, fmt.Errorf("insert product like: %w", err)
	}
	return r.countLikes(ctx, productID)
}

func (r *productDAO) UnlikeProductDAO(ctx context.Context, userID, productID string) (int, error) {
	_, err := r.db.ExecContext(ctx,
		`DELETE FROM likes WHERE user_id = ? AND item_id = ?`,
		userID, productID,
	)
	if err != nil {
		return 0, fmt.Errorf("delete product like: %w", err)
	}
	return r.countLikes(ctx, productID)
}

func (r *productDAO) countLikes(ctx context.Context, productID string) (int, error) {
	var count int
	if err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM likes WHERE item_id = ?`,
		productID,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("count product likes: %w", err)
	}
	return count, nil
}

func (r *productDAO) ListImagePathsDAO(ctx context.Context, productID string) ([]string, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT image_path FROM item_images WHERE item_id = ? ORDER BY display_order, created_at`,
		productID,
	)
	if err != nil {
		return nil, fmt.Errorf("list product images: %w", err)
	}
	defer rows.Close()

	paths := make([]string, 0)
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, fmt.Errorf("scan product image: %w", err)
		}
		paths = append(paths, path)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product images: %w", err)
	}
	return paths, nil
}

func (r *productDAO) ListPricesByCategoryDAO(ctx context.Context, category string) ([]int, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT price FROM items WHERE category = ? ORDER BY price`,
		category,
	)
	if err != nil {
		return nil, fmt.Errorf("list prices by category: %w", err)
	}
	defer rows.Close()
	return collectPrices(rows)
}

func (r *productDAO) ListPricesBySubcategoryDAO(ctx context.Context, category, subcategory string) ([]int, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT price FROM items WHERE category = ? AND subcategory = ? ORDER BY price`,
		category, subcategory,
	)
	if err != nil {
		return nil, fmt.Errorf("list prices by subcategory: %w", err)
	}
	defer rows.Close()
	return collectPrices(rows)
}

func collectPrices(rows *sql.Rows) ([]int, error) {
	prices := make([]int, 0)
	for rows.Next() {
		var price int
		if err := rows.Scan(&price); err != nil {
			return nil, fmt.Errorf("scan product price: %w", err)
		}
		prices = append(prices, price)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate product prices: %w", err)
	}
	return prices, nil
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
