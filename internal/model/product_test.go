package model

import (
	"encoding/json"
	"testing"
)

func TestProductJSONUsesSchemaAlignedFields(t *testing.T) {
	const input = `{"quality":"good","soldStatus":"available","imagePath":"./images/item.jpg"}`
	var item Product
	if err := json.Unmarshal([]byte(input), &item); err != nil {
		t.Fatal(err)
	}
	if item.Quality != "good" || item.SoldStatus != ItemStatusAvailable || item.ImagePath != "./images/item.jpg" {
		t.Fatalf("decoded product = %+v", item)
	}

	encoded, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"quality", "soldStatus", "imagePath"} {
		if _, ok := fields[field]; !ok {
			t.Errorf("marshaled product missing %q", field)
		}
	}
	for _, oldField := range []string{"condition", "status", "imageUrl"} {
		if _, ok := fields[oldField]; ok {
			t.Errorf("marshaled product unexpectedly contains %q", oldField)
		}
	}
}

func TestItemStatusValid(t *testing.T) {
	tests := []struct {
		status ItemStatus
		valid  bool
	}{
		{status: ItemStatusAvailable, valid: true},
		{status: ItemStatusInTransaction, valid: true},
		{status: ItemStatusSold, valid: true},
		{status: ItemStatusPaused, valid: true},
		{status: ItemStatus("unknown"), valid: false},
	}

	for _, tt := range tests {
		if got := tt.status.Validate(); got != tt.valid {
			t.Errorf("%q.Validate() = %t, want %t", tt.status, got, tt.valid)
		}
	}
}
