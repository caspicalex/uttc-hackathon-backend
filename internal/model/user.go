package model

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	_ "image/jpeg"
	"strings"
)

const (
	maxAvatarDataSize = 256 << 10

	PolicyUnset = "unset"
	PolicyOK    = "ok"
	PolicyNG    = "ng"
)

type UserPreferences struct {
	SendReadReceipts       bool   `json:"sendReadReceipts"`
	AIAutoReplyEnabled     bool   `json:"aiAutoReplyEnabled"`
	AIShareScheduleEnabled bool   `json:"aiShareScheduleEnabled"`
	AIScheduleNote         string `json:"aiScheduleNote"`
	AIFAQNote              string `json:"aiFaqNote"`
	NoPets                 bool   `json:"noPets"`
	NonSmoker              bool   `json:"nonSmoker"`
	InstantBuyPolicy       string `json:"instantBuyPolicy"`
	PriceNegotiationPolicy string `json:"priceNegotiationPolicy"`
}

func normalizePolicy(value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return PolicyUnset, nil
	}
	switch trimmed {
	case PolicyUnset, PolicyOK, PolicyNG:
		return trimmed, nil
	default:
		return "", errors.New("invalid policy value")
	}
}

func (p *UserPreferences) Validate() error {
	p.AIScheduleNote = strings.TrimSpace(p.AIScheduleNote)
	p.AIFAQNote = strings.TrimSpace(p.AIFAQNote)
	if len([]rune(p.AIScheduleNote)) > 500 {
		return errors.New("aiScheduleNote is too long")
	}
	if len([]rune(p.AIFAQNote)) > 500 {
		return errors.New("aiFaqNote is too long")
	}
	var err error
	if p.InstantBuyPolicy, err = normalizePolicy(p.InstantBuyPolicy); err != nil {
		return errors.New("invalid instantBuyPolicy")
	}
	if p.PriceNegotiationPolicy, err = normalizePolicy(p.PriceNegotiationPolicy); err != nil {
		return errors.New("invalid priceNegotiationPolicy")
	}
	return nil
}

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	AvatarData   string `json:"avatarData,omitempty"`
	Password     string `json:"-"`
	PasswordHash []byte `json:"-"`
}

type ShippingAddress struct {
	RecipientName string `json:"recipientName"`
	PostalCode    string `json:"postalCode"`
	Prefecture    string `json:"prefecture"`
	City          string `json:"city"`
	AddressLine1  string `json:"addressLine1"`
	AddressLine2  string `json:"addressLine2"`
	PhoneNumber   string `json:"phoneNumber"`
}

func (a ShippingAddress) Validate() error {
	fields := []struct {
		value string
		max   int
	}{
		{a.RecipientName, 100},
		{a.PostalCode, 8},
		{a.Prefecture, 20},
		{a.City, 100},
		{a.AddressLine1, 255},
		{a.AddressLine2, 255},
		{a.PhoneNumber, 20},
	}
	for _, field := range fields {
		if len([]rune(strings.TrimSpace(field.value))) > field.max {
			return errors.New("shipping address field is too long")
		}
	}
	if strings.TrimSpace(a.RecipientName) == "" ||
		strings.TrimSpace(a.Prefecture) == "" ||
		strings.TrimSpace(a.City) == "" ||
		strings.TrimSpace(a.AddressLine1) == "" {
		return errors.New("recipient, prefecture, city, and street address are required")
	}
	postalCode := strings.ReplaceAll(strings.TrimSpace(a.PostalCode), "-", "")
	if len(postalCode) != 7 || !isDigits(postalCode) {
		return errors.New("postal code must contain seven digits")
	}
	phoneNumber := strings.ReplaceAll(strings.TrimSpace(a.PhoneNumber), "-", "")
	if len(phoneNumber) < 10 || len(phoneNumber) > 11 || !isDigits(phoneNumber) {
		return errors.New("phone number must contain ten or eleven digits")
	}
	return nil
}

func isDigits(value string) bool {
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func ValidateAvatarData(data string) error {
	if data == "" {
		return nil
	}
	const prefix = "data:image/jpeg;base64,"
	if !strings.HasPrefix(data, prefix) {
		return errors.New("avatar must be a JPEG data URL")
	}
	encoded := strings.TrimPrefix(data, prefix)
	if len(encoded) > base64.StdEncoding.EncodedLen(maxAvatarDataSize) {
		return errors.New("avatar image is too large")
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(decoded) > maxAvatarDataSize {
		return errors.New("avatar image data is invalid")
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(decoded))
	if err != nil || config.Width < 1 || config.Height < 1 || config.Width > 512 || config.Height > 512 {
		return errors.New("avatar image dimensions are invalid")
	}
	return nil
}

func (u User) ValidateUserData(field string) error {
	switch field {
	case "username":
		if strings.TrimSpace(u.Username) == "" || len([]rune(u.Username)) > 100 {
			return errors.New("invalid username")
		}
	case "email":
		email := strings.TrimSpace(u.Email)
		if email == "" || !strings.Contains(email, "@") || len(email) > 255 {
			return errors.New("invalid email")
		}
	case "password":
		if len(u.Password) < 8 || len(u.Password) > 72 {
			return errors.New("invalid password")
		}
	default:
		return errors.New("unknown validation field")
	}
	return nil
}

func (u User) Public() User {
	u.Password = ""
	u.PasswordHash = nil
	return u
}
