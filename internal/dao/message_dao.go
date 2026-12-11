package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"uttc/hackathon/internal/model"
)

const onlineWindow = 5 * time.Minute

func isRecentlyActive(lastActive sql.NullTime) bool {
	if !lastActive.Valid {
		return false
	}
	return time.Since(lastActive.Time.UTC()) <= onlineWindow
}

const conversationColumns = `
	c.id, c.item_id, c.buyer_id, buyer.username, c.seller_id, seller.username,
	buyer.last_active_at, seller.last_active_at,
	buyer.ai_auto_reply_enabled, seller.ai_auto_reply_enabled,
	buyer.ai_share_schedule_enabled, seller.ai_share_schedule_enabled,
	m.id, m.sender_id, message_sender.username, m.content, m.created_at, m.is_ai_generated,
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
	m.id, m.sender_id, sender.username, m.content, m.created_at, m.read_at, m.is_ai_generated,
	m.conversation_id, m.item_id, m.receiver_id`

type MessageRepository interface {
	CreateOrGetConversationDAO(context.Context, string, string, string) (model.Conversation, bool, error)
	FindConversationDAO(context.Context, string, string, string) (model.Conversation, error)
	ListConversationsDAO(context.Context, string) ([]model.Conversation, error)
	ListMessagesDAO(context.Context, string) ([]model.Message, error)
	CreateMessageDAO(context.Context, model.Message) error
	MarkMessagesReadDAO(context.Context, string, string) error
	ToggleReactionDAO(context.Context, string, string, string) ([]model.MessageReaction, error)
	GetDMAutoReplyContextDAO(context.Context, string, string, string) (model.DMAutoReplyContext, error)
}

type messageDAO struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) MessageRepository {
	return &messageDAO{db: db}
}

func (r *messageDAO) CreateOrGetConversationDAO(
	ctx context.Context,
	conversationID, itemID, buyerID string,
) (model.Conversation, bool, error) {
	var sellerID string
	if err := r.db.QueryRowContext(ctx,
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

	result, err := r.db.ExecContext(ctx,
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

	thread, err := r.FindConversationDAO(ctx, "", itemID, buyerID)
	if err != nil {
		return model.Conversation{}, false, err
	}
	return thread, created == 1, nil
}

func (r *messageDAO) FindConversationDAO(ctx context.Context, conversationID, itemID, buyerID string) (model.Conversation, error) {
	query := `SELECT c.id, c.item_id, c.buyer_id, buyer.username, c.seller_id, seller.username,
		buyer.last_active_at, seller.last_active_at,
		buyer.ai_auto_reply_enabled, seller.ai_auto_reply_enabled,
		buyer.ai_share_schedule_enabled, seller.ai_share_schedule_enabled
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
	var buyerLastActive, sellerLastActive sql.NullTime
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&thread.ID, &thread.ProductID, &thread.BuyerID, &thread.BuyerUsername, &thread.SellerID, &thread.SellerUsername,
		&buyerLastActive, &sellerLastActive,
		&thread.BuyerAIAutoReplyEnabled, &thread.SellerAIAutoReplyEnabled,
		&thread.BuyerAIShareScheduleEnabled, &thread.SellerAIShareScheduleEnabled,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Conversation{}, model.ErrNotFound
	}
	if err != nil {
		return model.Conversation{}, fmt.Errorf("get conversation: %w", err)
	}
	thread.BuyerOnline = isRecentlyActive(buyerLastActive)
	thread.SellerOnline = isRecentlyActive(sellerLastActive)
	thread.Messages = []model.Message{}
	return thread, nil
}

func (r *messageDAO) ListConversationsDAO(ctx context.Context, userID string) ([]model.Conversation, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+conversationColumns+` FROM conversations c`+
			conversationJoins+` WHERE c.buyer_id = ? OR c.seller_id = ?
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
		var buyerLastActive, sellerLastActive sql.NullTime
		var latestMessageID, senderID, senderName, content sql.NullString
		var createdAt sql.NullTime
		var isAIGenerated sql.NullBool
		var messageConversationID, messageItemID, receiverID sql.NullString
		if err := rows.Scan(
			&thread.ID, &thread.ProductID, &thread.BuyerID, &thread.BuyerUsername, &thread.SellerID, &thread.SellerUsername,
			&buyerLastActive, &sellerLastActive,
			&thread.BuyerAIAutoReplyEnabled, &thread.SellerAIAutoReplyEnabled,
			&thread.BuyerAIShareScheduleEnabled, &thread.SellerAIShareScheduleEnabled,
			&latestMessageID, &senderID, &senderName, &content, &createdAt, &isAIGenerated,
			&messageConversationID, &messageItemID, &receiverID,
		); err != nil {
			return nil, fmt.Errorf("scan conversation: %w", err)
		}
		thread.BuyerOnline = isRecentlyActive(buyerLastActive)
		thread.SellerOnline = isRecentlyActive(sellerLastActive)
		thread.Messages = []model.Message{}
		if latestMessageID.Valid {
			thread.Messages = append(thread.Messages, model.Message{
				ID: latestMessageID.String, SenderID: senderID.String, SenderUsername: senderName.String,
				Text: content.String, CreatedAt: createdAt.Time, IsAIGenerated: isAIGenerated.Bool,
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

func (r *messageDAO) ListMessagesDAO(ctx context.Context, conversationID string) ([]model.Message, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+messageColumns+` FROM messages m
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
	indexByID := make(map[string]int)
	for rows.Next() {
		var message model.Message
		var readAt sql.NullTime
		if err := rows.Scan(
			&message.ID, &message.SenderID, &message.SenderUsername, &message.Text, &message.CreatedAt, &readAt, &message.IsAIGenerated,
			&message.ConversationID, &message.ProductID, &message.ReceiverID,
		); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		if readAt.Valid {
			t := readAt.Time
			message.ReadAt = &t
		}
		indexByID[message.ID] = len(messages)
		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate messages: %w", err)
	}
	if len(messages) == 0 {
		return messages, nil
	}

	reactionRows, err := r.db.QueryContext(ctx,
		`SELECT r.message_id, r.user_id, r.emoji
		FROM message_reactions r
		JOIN messages m ON m.id = r.message_id
		WHERE m.conversation_id = ?
		ORDER BY r.created_at ASC`,
		conversationID,
	)
	if err != nil {
		return nil, fmt.Errorf("list message reactions: %w", err)
	}
	defer reactionRows.Close()
	for reactionRows.Next() {
		var messageID, userID, emoji string
		if err := reactionRows.Scan(&messageID, &userID, &emoji); err != nil {
			return nil, fmt.Errorf("scan message reaction: %w", err)
		}
		if idx, ok := indexByID[messageID]; ok {
			messages[idx].Reactions = append(messages[idx].Reactions, model.MessageReaction{
				UserID: userID,
				Emoji:  emoji,
			})
		}
	}
	if err := reactionRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate message reactions: %w", err)
	}
	return messages, nil
}

func (r *messageDAO) MarkMessagesReadDAO(ctx context.Context, conversationID, receiverID string) error {
	var sendReadReceipts bool
	if err := r.db.QueryRowContext(ctx,
		`SELECT send_read_receipts FROM users WHERE id = ?`,
		receiverID,
	).Scan(&sendReadReceipts); err != nil {
		return fmt.Errorf("check read receipt preference: %w", err)
	}
	if !sendReadReceipts {
		return nil
	}
	_, err := r.db.ExecContext(ctx,
		`UPDATE messages SET read_at = UTC_TIMESTAMP()
		WHERE conversation_id = ? AND receiver_id = ? AND read_at IS NULL`,
		conversationID, receiverID,
	)
	if err != nil {
		return fmt.Errorf("mark messages read: %w", err)
	}
	return nil
}

func (r *messageDAO) ToggleReactionDAO(ctx context.Context, messageID, userID, emoji string) ([]model.MessageReaction, error) {
	var senderID, buyerID, sellerID string
	err := r.db.QueryRowContext(ctx,
		`SELECT m.sender_id, c.buyer_id, c.seller_id
		FROM messages m
		JOIN conversations c ON c.id = m.conversation_id
		WHERE m.id = ?`,
		messageID,
	).Scan(&senderID, &buyerID, &sellerID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find message for reaction: %w", err)
	}
	if (userID != buyerID && userID != sellerID) || userID == senderID {
		return nil, model.ErrForbidden
	}

	var existingEmoji string
	err = r.db.QueryRowContext(ctx,
		`SELECT emoji FROM message_reactions WHERE message_id = ? AND user_id = ?`,
		messageID, userID,
	).Scan(&existingEmoji)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("find existing reaction: %w", err)
	}

	if emoji == "" || (err == nil && existingEmoji == emoji) {
		if _, err := r.db.ExecContext(ctx,
			`DELETE FROM message_reactions WHERE message_id = ? AND user_id = ?`,
			messageID, userID,
		); err != nil {
			return nil, fmt.Errorf("delete message reaction: %w", err)
		}
	} else {
		if _, err := r.db.ExecContext(ctx,
			`INSERT INTO message_reactions (message_id, user_id, emoji)
			VALUES (?, ?, ?)
			ON DUPLICATE KEY UPDATE emoji = VALUES(emoji), created_at = CURRENT_TIMESTAMP`,
			messageID, userID, emoji,
		); err != nil {
			return nil, fmt.Errorf("upsert message reaction: %w", err)
		}
	}

	rows, err := r.db.QueryContext(ctx,
		`SELECT user_id, emoji FROM message_reactions WHERE message_id = ? ORDER BY created_at ASC`,
		messageID,
	)
	if err != nil {
		return nil, fmt.Errorf("list updated reactions: %w", err)
	}
	defer rows.Close()
	reactions := make([]model.MessageReaction, 0)
	for rows.Next() {
		var reaction model.MessageReaction
		if err := rows.Scan(&reaction.UserID, &reaction.Emoji); err != nil {
			return nil, fmt.Errorf("scan updated reaction: %w", err)
		}
		reactions = append(reactions, reaction)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate updated reactions: %w", err)
	}
	return reactions, nil
}

func (r *messageDAO) CreateMessageDAO(ctx context.Context, message model.Message) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO messages
		(id, conversation_id, item_id, sender_id, receiver_id, content, is_ai_generated)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		message.ID, message.ConversationID, message.ProductID, message.SenderID, message.ReceiverID, message.Text, message.IsAIGenerated,
	)
	if err != nil {
		return fmt.Errorf("insert message: %w", err)
	}
	return nil
}

func (r *messageDAO) GetDMAutoReplyContextDAO(
	ctx context.Context,
	conversationID, itemID, receiverID string,
) (model.DMAutoReplyContext, error) {
	var out model.DMAutoReplyContext
	var scheduleNote, faqNote sql.NullString
	err := r.db.QueryRowContext(ctx,
		`SELECT username, send_read_receipts, ai_auto_reply_enabled, ai_share_schedule_enabled,
			ai_schedule_note, ai_faq_note,
			no_pets, non_smoker, instant_buy_policy, price_negotiation_policy
		FROM users WHERE id = ?`,
		receiverID,
	).Scan(
		&out.ReceiverUsername,
		&out.ReceiverPrefs.SendReadReceipts,
		&out.ReceiverPrefs.AIAutoReplyEnabled,
		&out.ReceiverPrefs.AIShareScheduleEnabled,
		&scheduleNote,
		&faqNote,
		&out.ReceiverPrefs.NoPets,
		&out.ReceiverPrefs.NonSmoker,
		&out.ReceiverPrefs.InstantBuyPolicy,
		&out.ReceiverPrefs.PriceNegotiationPolicy,
	)
	if err != nil {
		return model.DMAutoReplyContext{}, fmt.Errorf("load auto-reply receiver preferences: %w", err)
	}
	if scheduleNote.Valid {
		out.ReceiverPrefs.AIScheduleNote = scheduleNote.String
	}
	if faqNote.Valid {
		out.ReceiverPrefs.AIFAQNote = faqNote.String
	}
	if !out.ReceiverPrefs.AIAutoReplyEnabled {
		return out, nil
	}

	var details sql.NullString
	if err := r.db.QueryRowContext(ctx,
		`SELECT title, price, details FROM items WHERE id = ?`,
		itemID,
	).Scan(&out.ProductTitle, &out.ProductPrice, &details); err == nil && details.Valid {
		out.ProductDetails = details.String
	}

	messages, err := r.ListMessagesDAO(ctx, conversationID)
	if err == nil {
		if len(messages) > 8 {
			messages = messages[len(messages)-8:]
		}
		out.RecentMessages = messages
	}
	return out, nil
}

func ensureConversationTx(ctx context.Context, tx *sql.Tx, conversationID, itemID, buyerID, sellerID string) error {
	_, err := tx.ExecContext(ctx,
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
