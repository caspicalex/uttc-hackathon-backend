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

func CreateConversationUsecase(db *sql.DB, productID, buyerID string) (model.Conversation, bool, error) {
	return dao.CreateOrGetConversationDAO(db, ulid.Make().String(), productID, buyerID)
}

func ListConversationsUsecase(db *sql.DB, userID string) ([]model.Conversation, error) {
	return dao.ListConversationsDAO(db, userID)
}

func ListMessagesUsecase(db *sql.DB, conversationID, userID string) ([]model.Message, error) {
	thread, err := dao.GetConversationDAO(db, conversationID, "", "")
	if err != nil {
		return nil, err
	}
	if thread.BuyerID != userID && thread.SellerID != userID {
		return nil, model.ErrForbidden
	}
	return dao.ListMessagesDAO(db, conversationID)
}

func SendMessageUsecase(db *sql.DB, conversationID, senderID, text string) (model.Message, error) {
	text = strings.TrimSpace(text)
	if text == "" || len(text) > 2000 {
		return model.Message{}, model.ErrInvalid
	}
	thread, err := dao.GetConversationDAO(db, conversationID, "", "")
	if err != nil {
		return model.Message{}, err
	}
	var receiverID, senderName string
	switch senderID {
	case thread.BuyerID:
		receiverID = thread.SellerID
		senderName = thread.BuyerUsername
	case thread.SellerID:
		receiverID = thread.BuyerID
		senderName = thread.SellerUsername
	default:
		return model.Message{}, model.ErrForbidden
	}
	message := model.Message{
		ID: ulid.Make().String(), ConversationID: conversationID, ProductID: thread.ProductID,
		SenderID: senderID, SenderUsername: senderName, ReceiverID: receiverID, Text: text, CreatedAt: time.Now().UTC(),
	}
	if err := dao.CreateMessageDAO(db, message); err != nil {
		return model.Message{}, fmt.Errorf("send message: %w", err)
	}
	return message, nil
}
