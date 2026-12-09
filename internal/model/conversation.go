package model

import "time"

type Message struct {
	ID             string    `json:"id"`
	SenderID       string    `json:"senderId"`
	SenderUsername string    `json:"senderUsername"`
	Text           string    `json:"text"`
	CreatedAt      time.Time `json:"createdAt"`
	ConversationID string    `json:"-"`
	ProductID      string    `json:"-"`
	ReceiverID     string    `json:"-"`
}

type Conversation struct {
	ID             string    `json:"id"`
	ProductID      string    `json:"productId"`
	BuyerID        string    `json:"buyerId"`
	BuyerUsername  string    `json:"buyerUsername"`
	SellerID       string    `json:"sellerId"`
	SellerUsername string    `json:"sellerUsername"`
	Messages       []Message `json:"messages"`
}
