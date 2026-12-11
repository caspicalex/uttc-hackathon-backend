package usecase

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/oklog/ulid/v2"
	"uttc/hackathon/internal/ai"
	"uttc/hackathon/internal/dao"
	"uttc/hackathon/internal/model"
)

type MessageService interface {
	CreateConversationUsecase(context.Context, string, string) (model.Conversation, bool, error)
	ListConversationsUsecase(context.Context, string) ([]model.Conversation, error)
	ListMessagesUsecase(context.Context, string, string) ([]model.Message, error)
	SendMessageUsecase(context.Context, string, string, string) (model.Message, error)
	ToggleReactionUsecase(context.Context, string, string, string) ([]model.MessageReaction, error)
}

type messageUsecase struct {
	repository dao.MessageRepository
}

func NewMessageService(repo dao.MessageRepository) MessageService {
	return &messageUsecase{repository: repo}
}

func (s *messageUsecase) CreateConversationUsecase(
	ctx context.Context,
	productID, buyerID string,
) (model.Conversation, bool, error) {
	return s.repository.CreateOrGetConversationDAO(ctx, ulid.Make().String(), productID, buyerID)
}

func (s *messageUsecase) ListConversationsUsecase(ctx context.Context, userID string) ([]model.Conversation, error) {
	return s.repository.ListConversationsDAO(ctx, userID)
}

func (s *messageUsecase) ListMessagesUsecase(ctx context.Context, conversationID, userID string) ([]model.Message, error) {
	thread, err := s.repository.FindConversationDAO(ctx, conversationID, "", "")
	if err != nil {
		return nil, err
	}
	if thread.BuyerID != userID && thread.SellerID != userID {
		return nil, model.ErrForbidden
	}
	if err := s.repository.MarkMessagesReadDAO(ctx, conversationID, userID); err != nil {
		return nil, err
	}
	return s.repository.ListMessagesDAO(ctx, conversationID)
}

var allowedReactionEmojis = map[string]bool{
	"👍":  true,
	"❤️": true,
	"😊":  true,
	"😂":  true,
	"😮":  true,
	"🙏":  true,
}

func (s *messageUsecase) ToggleReactionUsecase(ctx context.Context, messageID, userID, emoji string) ([]model.MessageReaction, error) {
	messageID = strings.TrimSpace(messageID)
	emoji = strings.TrimSpace(emoji)
	if messageID == "" || (emoji != "" && !allowedReactionEmojis[emoji]) {
		return nil, model.ErrInvalid
	}
	return s.repository.ToggleReactionDAO(ctx, messageID, userID, emoji)
}

func (s *messageUsecase) SendMessageUsecase(ctx context.Context, conversationID, senderID, text string) (model.Message, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > 2000 {
		return model.Message{}, model.ErrInvalid
	}
	thread, err := s.repository.FindConversationDAO(ctx, conversationID, "", "")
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
	if err := s.repository.CreateMessageDAO(ctx, message); err != nil {
		return model.Message{}, fmt.Errorf("send message: %w", err)
	}

	autoReply := s.maybeGenerateAutoReply(ctx, conversationID, thread.ProductID, senderID, receiverID, text)
	if autoReply != nil {
		message.AutoReply = autoReply
	}
	return message, nil
}

func (s *messageUsecase) maybeGenerateAutoReply(
	ctx context.Context,
	conversationID, productID, senderID, receiverID, incomingText string,
) *model.Message {
	replyCtx, err := s.repository.GetDMAutoReplyContextDAO(ctx, conversationID, productID, receiverID)
	if err != nil {
		log.Printf("[DM_AI] load context failed: %v", err)
		return nil
	}
	if !replyCtx.ReceiverPrefs.AIAutoReplyEnabled {
		return nil
	}

	history := make([]ai.ChatMessage, 0, len(replyCtx.RecentMessages))
	for _, m := range replyCtx.RecentMessages {
		role := "user"
		if m.SenderID == receiverID {
			role = "assistant"
		}
		history = append(history, ai.ChatMessage{Role: role, Content: m.Text})
	}

	aiInput := ai.DMAutoReplyInput{
		ProductTitle:           replyCtx.ProductTitle,
		ProductPrice:           replyCtx.ProductPrice,
		ProductDetails:         replyCtx.ProductDetails,
		ReceiverUsername:       replyCtx.ReceiverUsername,
		ShareScheduleEnabled:   replyCtx.ReceiverPrefs.AIShareScheduleEnabled,
		ScheduleNote:           replyCtx.ReceiverPrefs.AIScheduleNote,
		FAQNote:                replyCtx.ReceiverPrefs.AIFAQNote,
		NoPets:                 replyCtx.ReceiverPrefs.NoPets,
		NonSmoker:              replyCtx.ReceiverPrefs.NonSmoker,
		InstantBuyPolicy:       replyCtx.ReceiverPrefs.InstantBuyPolicy,
		PriceNegotiationPolicy: replyCtx.ReceiverPrefs.PriceNegotiationPolicy,
		History:                history,
		IncomingMessage:        incomingText,
	}

	replyText, err := ai.NewVertexGenerator().GenerateDMAutoReply(ctx, aiInput)
	if err != nil {
		log.Printf("[DM_AI] vertex generation failed, using fallback: %v", err)
		replyText = ai.BuildFallbackDMAutoReply(aiInput)
	}
	replyText = strings.TrimSpace(replyText)
	if replyText == "" {
		return nil
	}
	if utf8.RuneCountInString(replyText) > 2000 {
		replyText = string([]rune(replyText)[:2000])
	}

	autoMsg := model.Message{
		ID:             ulid.Make().String(),
		ConversationID: conversationID,
		ProductID:      productID,
		SenderID:       receiverID,
		SenderUsername: replyCtx.ReceiverUsername,
		ReceiverID:     senderID,
		Text:           replyText,
		CreatedAt:      time.Now().UTC().Add(time.Second),
		IsAIGenerated:  true,
	}
	if err := s.repository.CreateMessageDAO(ctx, autoMsg); err != nil {
		log.Printf("[DM_AI] save auto-reply failed: %v", err)
		return nil
	}
	return &autoMsg
}
