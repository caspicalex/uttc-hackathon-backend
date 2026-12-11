package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/oklog/ulid/v2"
	"uttc/hackathon/internal/model"
)

type PurchaseRepository interface {
	PurchaseDAO(context.Context, string, string, string, string) (model.Product, error)
}

type purchaseDAO struct {
	db *sql.DB
}

func NewPurchaseRepository(db *sql.DB) PurchaseRepository {
	return &purchaseDAO{db: db}
}

func (r *purchaseDAO) PurchaseDAO(
	ctx context.Context,
	purchaseID, conversationID, productID, buyerID string,
) (model.Product, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Product{}, fmt.Errorf("begin purchase: %w", err)
	}
	defer tx.Rollback()

	item, err := scanProduct(tx.QueryRowContext(ctx,
		`SELECT `+productColumns+` FROM items i `+productJoins+` WHERE i.id = ? FOR UPDATE`,
		productID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, model.ErrNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("lock product for purchase: %w", err)
	}
	if item.SoldStatus != model.ItemStatusAvailable {
		return model.Product{}, model.ErrConflict
	}
	if item.SellerID == buyerID {
		return model.Product{}, model.ErrInvalid
	}

	result, err := tx.ExecContext(ctx,
		`UPDATE items SET sold_status = ? WHERE id = ? AND sold_status = ?`,
		string(model.ItemStatusSold), productID, string(model.ItemStatusAvailable),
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
	_, err = tx.ExecContext(ctx,
		`INSERT INTO purchases (id, buyer_id, item_id, purchase_price)
		VALUES (?, ?, ?, ?)`,
		purchaseID, buyerID, productID, item.Price,
	)
	if err != nil {
		return model.Product{}, fmt.Errorf("insert purchase: %w", err)
	}
	if err := ensureConversationTx(ctx, tx, conversationID, item.ID, buyerID, item.SellerID); err != nil {
		return model.Product{}, err
	}
	if err := sendPurchaseAutoReplyTx(ctx, tx, item.ID, buyerID, item.SellerID); err != nil {
		return model.Product{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Product{}, fmt.Errorf("commit purchase: %w", err)
	}

	item.SoldStatus = model.ItemStatusSold
	item.BuyerID = buyerID
	return item, nil
}

func sendPurchaseAutoReplyTx(ctx context.Context, tx *sql.Tx, itemID, buyerID, sellerID string) error {
	var autoReplyEnabled, shareScheduleEnabled bool
	var scheduleNote sql.NullString
	err := tx.QueryRowContext(ctx,
		`SELECT ai_auto_reply_enabled, ai_share_schedule_enabled, ai_schedule_note
		FROM users WHERE id = ?`,
		sellerID,
	).Scan(&autoReplyEnabled, &shareScheduleEnabled, &scheduleNote)
	if err != nil || !autoReplyEnabled {
		return nil
	}

	var convID string
	if err := tx.QueryRowContext(ctx,
		`SELECT id FROM conversations WHERE item_id = ? AND buyer_id = ?`,
		itemID, buyerID,
	).Scan(&convID); err != nil {
		return nil
	}

	var text string
	if shareScheduleEnabled && scheduleNote.Valid && strings.TrimSpace(scheduleNote.String) != "" {
		text = fmt.Sprintf(
			"この度はご購入いただきありがとうございます！\n【発送・対応予定】%s\n発送手続きが完了しましたら改めてご連絡いたしますので、今しばらくお待ちください。",
			strings.TrimSpace(scheduleNote.String),
		)
	} else {
		text = "この度はご購入いただきありがとうございます！\n発送準備が整い次第ご連絡いたしますので、今しばらくお待ちください。"
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO messages (id, conversation_id, item_id, sender_id, receiver_id, content, is_ai_generated)
		VALUES (?, ?, ?, ?, ?, ?, TRUE)`,
		ulid.Make().String(), convID, itemID, sellerID, buyerID, text,
	)
	if err != nil {
		return fmt.Errorf("insert purchase auto-reply: %w", err)
	}
	return nil
}
