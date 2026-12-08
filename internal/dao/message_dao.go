package dao

import (
	"database/sql"
	"errors"
	"fmt"

	"uttc/hackathon/internal/model"
)

const conversationColumns = `
	c.id, c.item_id, c.buyer_id, buyer.username, c.seller_id, seller.username,
	m.id, m.sender_id, message_sender.username, m.content, m.created_at,
	m.conversation_id, m.item_id, m.receiver_id`

const conversationJoins = `
	JOIN users buyer ON buyer.id = c.buyer_id
	JOIN users seller ON seller.id = c.seller_id
	LEFT JOIN messages m ON m.id = (
		SELECT latest.id FROM messages latest
		WHERE latest.conversation_id = c.id
		ORDER BY latest.created_at DESC, latest.id DESC
		LIMIT 1
	)
	LEFT JOIN users message_sender ON message_sender.id = m.sender_id`

const messageColumns = `
	m.id, m.sender_id, sender.username, m.content, m.created_at,
	m.conversation_id, m.item_id, m.receiver_id`


func CreateOrGetConversationDAO(
	db *sql.DB,
	conversationID, itemID, buyerID string,
) (model.Conversation, bool, error) {
	var sellerID string
	if err := db.QueryRow(
		`SELECT seller_id FROM items WHERE id = ?`,
		itemID,
	).Scan(&sellerID); errors.Is(err, sql.ErrNoRows) {
		return model.Conversation{}, false, model.ErrNotFound
	} else if err != nil {
		return model.Conversation{}, false, fmt.Errorf("find conversation product: %w", err)
	}
	if sellerID == buyerID {
		return model.Conversation{}, false, model.ErrInvalid
	}

	result, err := db.Exec(
		`INSERT INTO conversations (id, item_id, buyer_id, seller_id)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE item_id = VALUES(item_id)`,
		conversationID, itemID, buyerID, sellerID,
	)
	if err != nil {
		return model.Conversation{}, false, fmt.Errorf("create conversation: %w", err)
	}
	created, err := result.RowsAffected()
	if err != nil {
		return model.Conversation{}, false, fmt.Errorf("check conversation insert: %w", err)
	}

	thread, err := GetConversationDAO(db, "", itemID, buyerID)
	if err != nil {
		return model.Conversation{}, false, err
	}
	return thread, created == 1, nil
}

func GetConversationDAO(db *sql.DB, conversationID, itemID, buyerID string) (model.Conversation, error) {
	query := `SELECT c.id, c.item_id, c.buyer_id, buyer.username, c.seller_id, seller.username
		FROM conversations c
		JOIN users buyer ON buyer.id = c.buyer_id
		JOIN users seller ON seller.id = c.seller_id`
	args := make([]any, 0, 2)
	if conversationID != "" {
		query += ` WHERE c.id = ?`
		args = append(args, conversationID)
	} else {
		query += ` WHERE c.item_id = ? AND c.buyer_id = ?`
		args = append(args, itemID, buyerID)
	}
	var thread model.Conversation
	err := db.QueryRow(query, args...).Scan(
		&thread.ID, &thread.ProductID, &thread.BuyerID, &thread.BuyerUsername, &thread.SellerID, &thread.SellerUsername,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Conversation{}, model.ErrNotFound
	}
	if err != nil {
		return model.Conversation{}, fmt.Errorf("get conversation: %w", err)
	}
	thread.Messages = []model.Message{}
	return thread, nil
}

func ListConversationsDAO(db *sql.DB, userID string) ([]model.Conversation, error) {
	rows, err := db.Query(
		`SELECT ` + conversationColumns + ` FROM conversations c` +
		conversationJoins + ` WHERE c.buyer_id = ? OR c.seller_id = ?
		ORDER BY c.created_at DESC`,
		userID, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()
	threads := make([]model.Conversation, 0)
	for rows.Next() {
		var thread model.Conversation
		var latestMessageID, senderID, senderName, content sql.NullString
		var createdAt sql.NullTime
		var messageConversationID, messageItemID, receiverID sql.NullString
		if err := rows.Scan(
			&thread.ID, &thread.ProductID, &thread.BuyerID, &thread.BuyerUsername, &thread.SellerID, &thread.SellerUsername,
			&latestMessageID, &senderID, &senderName, &content, &createdAt,
			&messageConversationID, &messageItemID, &receiverID,
		); err != nil {
			return nil, fmt.Errorf("scan conversation: %w", err)
		}
		thread.Messages = []model.Message{}
		if latestMessageID.Valid {
			thread.Messages = append(thread.Messages, model.Message{
				ID: latestMessageID.String, SenderID: senderID.String, SenderUsername: senderName.String,
				Text: content.String, CreatedAt: createdAt.Time,
				ConversationID: messageConversationID.String, ProductID: messageItemID.String,
				ReceiverID: receiverID.String,
			})
		}
		threads = append(threads, thread)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate conversations: %w", err)
	}
	return threads, nil
}

func ListMessagesDAO(db *sql.DB, conversationID string) ([]model.Message, error) {
	rows, err := db.Query(
		`SELECT ` + messageColumns + ` FROM messages m
		JOIN users sender ON sender.id = m.sender_id
		WHERE m.conversation_id = ?
		ORDER BY m.created_at ASC`,
		conversationID,
	)
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()
	messages := make([]model.Message, 0)
	for rows.Next() {
		var message model.Message
		if err := rows.Scan(
			&message.ID, &message.SenderID, &message.SenderUsername, &message.Text, &message.CreatedAt,
			&message.ConversationID, &message.ProductID, &message.ReceiverID,
		); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}
	return messages, nil
}

func CreateMessageDAO(db *sql.DB, message model.Message) error {
	_, err := db.Exec(
		`INSERT INTO messages
		(id, conversation_id, item_id, sender_id, receiver_id, content)
		VALUES (?, ?, ?, ?, ?, ?)`,
		message.ID, message.ConversationID, message.ProductID, message.SenderID, message.ReceiverID, message.Text,
	)
	if err != nil {
		return fmt.Errorf("insert message: %w", err)
	}
	return nil
}

func ensureConversationTx(tx *sql.Tx, conversationID, itemID, buyerID, sellerID string) error {
	_, err := tx.Exec(
		`INSERT INTO conversations (id, item_id, buyer_id, seller_id)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE item_id = VALUES(item_id)`,
		conversationID, itemID, buyerID, sellerID,
	)
	if err != nil {
		return fmt.Errorf("create purchase conversation: %w", err)
	}
	return nil
}
