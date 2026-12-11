package model

import "time"

type Product struct {
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Price          int        `json:"price"`
	Category       string     `json:"category"`
	Subcategory    string     `json:"subcategory"`
	Quality        string     `json:"quality"`
	SoldStatus     ItemStatus `json:"soldStatus"`
	ImagePath      string     `json:"imagePath"`
	ImagePaths     []string   `json:"imagePaths,omitempty"`
	SellerID       string     `json:"sellerId"`
	SellerUsername string     `json:"sellerUsername"`
	BuyerID        string     `json:"-"`
	LengthMM       *float64   `json:"lengthMm,omitempty"`
	WidthMM        *float64   `json:"widthMm,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
}

type LikeStatus struct {
	Liked     bool `json:"liked"`
	LikeCount int  `json:"likeCount"`
}

type ItemStatus string

const (
	ItemStatusAvailable     ItemStatus = "available"
	ItemStatusInTransaction ItemStatus = "in_transaction"
	ItemStatusSold          ItemStatus = "sold"
	ItemStatusPaused        ItemStatus = "paused"
)

func (s ItemStatus) Validate() bool {
	switch s {
	case ItemStatusAvailable, ItemStatusInTransaction, ItemStatusSold, ItemStatusPaused:
		return true
	default:
		return false
	}
}
