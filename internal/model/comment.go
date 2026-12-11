package model

import "time"

type ItemComment struct {
	ID         string    `json:"id"`
	ItemID     string    `json:"itemId"`
	UserID     string    `json:"userId"`
	Username   string    `json:"username"`
	AvatarData string    `json:"avatarData,omitempty"`
	IsSeller   bool      `json:"isSeller"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"createdAt"`
}

type PublicUserProfile struct {
	ID                     string    `json:"id"`
	Username               string    `json:"username"`
	AvatarData             string    `json:"avatarData,omitempty"`
	Rating                 float64   `json:"rating"`
	ReviewCount            int       `json:"reviewCount"`
	ListingCount           int       `json:"listingCount"`
	SoldCount              int       `json:"soldCount"`
	FollowerCount          int       `json:"followerCount"`
	FollowingCount         int       `json:"followingCount"`
	IsFollowing            bool      `json:"isFollowing"`
	NoPets                 bool      `json:"noPets"`
	NonSmoker              bool      `json:"nonSmoker"`
	InstantBuyPolicy       string    `json:"instantBuyPolicy"`
	PriceNegotiationPolicy string    `json:"priceNegotiationPolicy"`
	Items                  []Product `json:"items"`
	CreatedAt              time.Time `json:"createdAt"`
}

type FollowStatus struct {
	FollowerCount int  `json:"followerCount"`
	IsFollowing   bool `json:"isFollowing"`
}
