package model

import "testing"

func TestShippingAddressValidate(t *testing.T) {
	valid := ShippingAddress{
		RecipientName: "山田 花子",
		PostalCode:    "123-4567",
		Prefecture:    "東京都",
		City:          "渋谷区",
		AddressLine1:  "神南1-2-3",
		AddressLine2:  "nookマンション101",
		PhoneNumber:   "090-1234-5678",
	}

	tests := []struct {
		name    string
		address ShippingAddress
		wantErr bool
	}{
		{name: "valid address", address: valid},
		{
			name:    "missing recipient",
			address: ShippingAddress{PostalCode: valid.PostalCode, Prefecture: valid.Prefecture, City: valid.City, AddressLine1: valid.AddressLine1, PhoneNumber: valid.PhoneNumber},
			wantErr: true,
		},
		{
			name:    "invalid postal code",
			address: ShippingAddress{RecipientName: valid.RecipientName, PostalCode: "12A-4567", Prefecture: valid.Prefecture, City: valid.City, AddressLine1: valid.AddressLine1, PhoneNumber: valid.PhoneNumber},
			wantErr: true,
		},
		{
			name:    "invalid phone number",
			address: ShippingAddress{RecipientName: valid.RecipientName, PostalCode: valid.PostalCode, Prefecture: valid.Prefecture, City: valid.City, AddressLine1: valid.AddressLine1, PhoneNumber: "090-1234"},
			wantErr: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.address.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}
