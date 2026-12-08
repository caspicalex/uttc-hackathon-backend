package model

import "time"

type Product struct {
	ID             string    `json:"id"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Price          int       `json:"price"`
	Category       string    `json:"category"`
	Quality        string    `json:"quality"`
	SoldStatus     string    `json:"soldStatus"`
	ImagePath      string    `json:"imagePath"`
	SellerID       string    `json:"sellerId"`
	SellerUsername string    `json:"sellerUsername"`
	BuyerID        string    `json:"-"`
	LengthMM       *float64  `json:"lengthMm,omitempty"`
	WidthMM        *float64  `json:"widthMm,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
}
