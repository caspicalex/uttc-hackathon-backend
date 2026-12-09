package model

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"
)

func TestUserValidateUserData(t *testing.T) {
	tests := []struct {
		name    string
		user    User
		field   string
		wantErr bool
	}{
		{name: "valid username", user: User{Username: "seller"}, field: "username"},
		{name: "empty username", user: User{}, field: "username", wantErr: true},
		{name: "username over limit", user: User{Username: strings.Repeat("a", 101)}, field: "username", wantErr: true},
		{name: "valid email", user: User{Email: "seller@example.com"}, field: "email"},
		{name: "invalid email", user: User{Email: "seller"}, field: "email", wantErr: true},
		{name: "valid password", user: User{Password: "12345678"}, field: "password"},
		{name: "short password", user: User{Password: "short"}, field: "password", wantErr: true},
		{name: "unknown field", user: User{}, field: "age", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.user.ValidateUserData(tt.field)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate(%q) error = %v, wantErr %t", tt.field, err, tt.wantErr)
			}
		})
	}
}

func TestValidateAvatarData(t *testing.T) {
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1)), nil); err != nil {
		t.Fatal(err)
	}
	valid := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())

	tests := []struct {
		name string
		data string
		want bool
	}{
		{name: "empty avatar clears value", data: ""},
		{name: "valid jpeg", data: valid},
		{name: "wrong data url type", data: "data:image/png;base64,AAAA", want: true},
		{name: "invalid base64", data: "data:image/jpeg;base64,not-base64!", want: true},
		{name: "invalid jpeg", data: "data:image/jpeg;base64,AAAA", want: true},
		{name: "oversized encoded image", data: "data:image/jpeg;base64," + strings.Repeat("A", base64.StdEncoding.EncodedLen(maxAvatarDataSize)+4), want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateAvatarData(tt.data)
			if (err != nil) != tt.want {
				t.Fatalf("ValidateAvatarData() error = %v, wantErr %t", err, tt.want)
			}
		})
	}
}

func TestValidateAvatarDataRejectsLargeDimensions(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 513, 1))
	for x := 0; x < 513; x++ {
		img.Set(x, 0, color.White)
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, img, nil); err != nil {
		t.Fatal(err)
	}
	data := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	if err := ValidateAvatarData(data); err == nil {
		t.Fatal("ValidateAvatarData() accepted an image wider than 512 pixels")
	}
}
