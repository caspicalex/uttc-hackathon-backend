package model

import "time"

type MessageReaction struct {
	UserID string `json:"userId"`
	Emoji  string `json:"emoji"`
}

type Message struct {
	ID             string            `json:"id"`
	SenderID       string            `json:"senderId"`
	SenderUsername string            `json:"senderUsername"`
	Text           string            `json:"text"`
	CreatedAt      time.Time         `json:"createdAt"`
	ReadAt         *time.Time        `json:"readAt,omitempty"`
	IsAIGenerated  bool              `json:"isAiGenerated,omitempty"`
	Reactions      []MessageReaction `json:"reactions,omitempty"`
	AutoReply      *Message          `json:"autoReply,omitempty"`
	ConversationID string            `json:"-"`
	ProductID      string            `json:"-"`
	ReceiverID     string            `json:"-"`
}

type DMAutoReplyContext struct {
	ProductTitle       string
	ProductPrice       int
	ProductDetails     string
	ReceiverUsername   string
	ReceiverPrefs      UserPreferences
	RecentMessages     []Message
	IncomingMessage    string
	SenderIsBuyer      bool
}

type Conversation struct {
	ID                           string    `json:"id"`
	ProductID                    string    `json:"productId"`
	BuyerID                      string    `json:"buyerId"`
	BuyerUsername                string    `json:"buyerUsername"`
	SellerID                     string    `json:"sellerId"`
	SellerUsername               string    `json:"sellerUsername"`
	BuyerOnline                  bool      `json:"buyerOnline"`
	SellerOnline                 bool      `json:"sellerOnline"`
	BuyerAIAutoReplyEnabled      bool      `json:"buyerAiAutoReplyEnabled"`
	SellerAIAutoReplyEnabled     bool      `json:"sellerAiAutoReplyEnabled"`
	BuyerAIShareScheduleEnabled  bool      `json:"buyerAiShareScheduleEnabled"`
	SellerAIShareScheduleEnabled bool      `json:"sellerAiShareScheduleEnabled"`
	Messages                     []Message `json:"messages"`
}
