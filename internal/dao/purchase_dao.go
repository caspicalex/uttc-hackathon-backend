package dao

import (
	"database/sql"
	"errors"
	"fmt"

	"uttc/hackathon/internal/model"
)

func PurchaseProductDAO(
	db *sql.DB,
	purchaseID, conversationID, productID, buyerID string,
) (model.Product, error) {
	tx, err := db.Begin()
	if err != nil {
		return model.Product{}, fmt.Errorf("begin purchase: %w", err)
	}
	defer tx.Rollback()

	item, err := scanProduct(tx.QueryRow(
		`SELECT `+productColumns+productJoins+` WHERE i.id = ? FOR UPDATE`,
		productID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, model.ErrNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("lock product for purchase: %w", err)
	}
	if item.SoldStatus != "available" {
		return model.Product{}, model.ErrConflict
	}
	if item.SellerID == buyerID {
		return model.Product{}, model.ErrInvalid
	}

	result, err := tx.Exec(
		`UPDATE items SET sold_status = 'sold' WHERE id = ? AND sold_status = 'available'`,
		productID,
	)
	if err != nil {
		return model.Product{}, fmt.Errorf("mark product sold: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return model.Product{}, fmt.Errorf("check product update: %w", err)
	}
	if affected != 1 {
		return model.Product{}, model.ErrConflict
	}
	_, err = tx.Exec(
		`INSERT INTO purchases (id, buyer_id, item_id, purchase_price)
		VALUES (?, ?, ?, ?)`,
		purchaseID, buyerID, productID, item.Price,
	)
	if err != nil {
		return model.Product{}, fmt.Errorf("insert purchase: %w", err)
	}
	if err := ensureConversationTx(tx, conversationID, item.ID, buyerID, item.SellerID); err != nil {
		return model.Product{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Product{}, fmt.Errorf("commit purchase: %w", err)
	}

	item.SoldStatus = "sold"
	item.BuyerID = buyerID
	return item, nil
}
