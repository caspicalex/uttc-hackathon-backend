package model

import (
	"strings"
	"testing"
)

func TestUserValidate(t *testing.T) {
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
			err := tt.user.Validate(tt.field)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate(%q) error = %v, wantErr %t", tt.field, err, tt.wantErr)
			}
		})
	}
}
